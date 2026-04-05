package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/app"
	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestE2ECreateRoomScheduleBooking(t *testing.T) {
	server := setupE2E(t)

	roomID := createTestRoom(t, server)
	createTestSchedule(t, server, roomID)

	userToken := dummyLogin(t, server, "user")

	date := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	slots := listAvailableSlots(t, server, roomID, userToken, date)
	if len(slots.Slots) == 0 {
		t.Fatal("no slots available")
	}

	slotID := slots.Slots[0].ID
	booking := createBooking(t, server, dto.CreateBookingRequest{
		SlotID:               slotID,
		CreateConferenceLink: true,
	}, userToken)

	if booking.Booking.SlotID != slotID {
		t.Fatalf("expected slot ID %s, got %s", slotID, booking.Booking.SlotID)
	}
	if booking.Booking.UserID == uuid.Nil {
		t.Fatal("user ID should not be nil")
	}
}

func TestE2ECancelBooking(t *testing.T) {
	server := setupE2E(t)

	roomID := createTestRoom(t, server)
	createTestSchedule(t, server, roomID)

	userToken := dummyLogin(t, server, "user")

	date := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	slots := listAvailableSlots(t, server, roomID, userToken, date)
	if len(slots.Slots) == 0 {
		t.Fatal("no slots available")
	}

	booking := createBooking(t, server, dto.CreateBookingRequest{
		SlotID:               slots.Slots[0].ID,
		CreateConferenceLink: true,
	}, userToken)

	cancelled := cancelBooking(t, server, booking.Booking.ID, userToken)
	if cancelled.Booking.Status != "cancelled" {
		t.Fatalf("expected status cancelled, got %s", cancelled.Booking.Status)
	}
}

func setupE2E(t *testing.T) *httptest.Server {
	t.Helper()

	ctx := context.Background()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:16",
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_DB":       "test_db",
				"POSTGRES_USER":     "testuser",
				"POSTGRES_PASSWORD": "testpass",
			},
			WaitingFor: wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = container.Terminate(ctx)
	})

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatal(err)
	}

	setEnv(t,
		"DB_HOST", host,
		"DB_PORT", port.Port(),
		"DB_USER", "testuser",
		"DB_PASSWORD", "testpass",
		"DB_NAME", "test_db",
		"JWT_KEY", "test_key",
	)

	initDB(t, host, port.Port())

	a := app.NewApp()
	server := httptest.NewServer(a.Router())

	t.Cleanup(server.Close)

	return server
}

func setEnv(t *testing.T, pairs ...string) {
	t.Helper()

	for i := 0; i < len(pairs); i += 2 {
		if err := os.Setenv(pairs[i], pairs[i+1]); err != nil {
			t.Fatal(err)
		}
	}
}

func initDB(t *testing.T, host, port string) {
	t.Helper()

	connStr := fmt.Sprintf("postgres://testuser:testpass@%s:%s/test_db?sslmode=disable", host, port)
	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())

	for _, file := range []string{
		"../../db/init/001-schema.sql",
		"../../db/init/002-indexes.sql",
	} {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		if _, err = conn.Exec(context.Background(), string(content)); err != nil {
			t.Fatal(err)
		}
	}
}

func createTestRoom(t *testing.T, server *httptest.Server) uuid.UUID {
	t.Helper()

	resp := createRoom(t, server, dto.CreateRoomRequest{
		Name:        "Test Room",
		Description: ptr("A test room"),
		Capacity:    ptr(10),
	})

	return resp.Room.ID
}

func createTestSchedule(t *testing.T, server *httptest.Server, roomID uuid.UUID) {
	t.Helper()

	createSchedule(t, server, roomID, dto.ScheduleDTO{
		RoomID:     roomID,
		StartTime:  "09:00",
		EndTime:    "18:00",
		DaysOfWeek: []int{1, 2, 3, 4, 5},
	})
}

func createRoom(t *testing.T, server *httptest.Server, req dto.CreateRoomRequest) dto.CreateRoomResponse {
	t.Helper()

	var resp dto.CreateRoomResponse
	doJSON(t, requestSpec{
		server:     server,
		method:     http.MethodPost,
		path:       "/rooms/create",
		token:      dummyLogin(t, server, "admin"),
		body:       req,
		wantStatus: http.StatusCreated,
		out:        &resp,
	})
	return resp
}

func createSchedule(t *testing.T, server *httptest.Server, roomID uuid.UUID, req dto.ScheduleDTO) dto.CreateScheduleResponse {
	t.Helper()

	var resp dto.CreateScheduleResponse
	doJSON(t, requestSpec{
		server:     server,
		method:     http.MethodPost,
		path:       fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		token:      dummyLogin(t, server, "admin"),
		body:       req,
		wantStatus: http.StatusCreated,
		out:        &resp,
	})
	return resp
}

func listAvailableSlots(t *testing.T, server *httptest.Server, roomID uuid.UUID, token, date string) dto.ListSlotsResponse {
	t.Helper()

	var resp dto.ListSlotsResponse
	doJSON(t, requestSpec{
		server:     server,
		method:     http.MethodGet,
		path:       fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date),
		token:      token,
		wantStatus: http.StatusOK,
		out:        &resp,
	})
	return resp
}

func createBooking(t *testing.T, server *httptest.Server, req dto.CreateBookingRequest, token string) dto.CreateBookingResponse {
	t.Helper()

	var resp dto.CreateBookingResponse
	doJSON(t, requestSpec{
		server:     server,
		method:     http.MethodPost,
		path:       "/bookings/create",
		token:      token,
		body:       req,
		wantStatus: http.StatusCreated,
		out:        &resp,
	})
	return resp
}

func cancelBooking(t *testing.T, server *httptest.Server, bookingID uuid.UUID, token string) dto.CancelBookingResponse {
	t.Helper()

	var resp dto.CancelBookingResponse
	doJSON(t, requestSpec{
		server:     server,
		method:     http.MethodPost,
		path:       fmt.Sprintf("/bookings/%s/cancel", bookingID),
		token:      token,
		wantStatus: http.StatusOK,
		out:        &resp,
	})
	return resp
}

func dummyLogin(t *testing.T, server *httptest.Server, role string) string {
	t.Helper()

	var resp dto.DummyLoginResponse
	doJSON(t, requestSpec{
		server:     server,
		method:     http.MethodPost,
		path:       "/dummyLogin",
		body:       dto.DummyLoginRequest{Role: role},
		wantStatus: http.StatusOK,
		out:        &resp,
	})
	return resp.Token
}

type requestSpec struct {
	server     *httptest.Server
	method     string
	path       string
	token      string
	body       any
	wantStatus int
	out        any
}

func doJSON(t *testing.T, spec requestSpec) {
	t.Helper()

	var body *bytes.Reader
	if spec.body == nil {
		body = bytes.NewReader(nil)
	} else {
		data, err := json.Marshal(spec.body)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(spec.method, spec.server.URL+spec.path, body)
	if err != nil {
		t.Fatal(err)
	}

	if spec.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if spec.token != "" {
		req.Header.Set("Authorization", "Bearer "+spec.token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != spec.wantStatus {
		t.Fatalf("expected %d, got %d", spec.wantStatus, resp.StatusCode)
	}

	if spec.out != nil {
		if err := json.NewDecoder(resp.Body).Decode(spec.out); err != nil {
			t.Fatal(err)
		}
	}
}

func ptr[T any](v T) *T {
	return &v
}
