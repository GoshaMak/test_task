package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/postgres"
)

type mockBookingRepository struct {
	bookSlotFunc         func(ctx context.Context, userID, slotID uuid.UUID, conferenceLink *string) (*domain.Booking, error)
	listAllFunc          func(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
	listUserBookingsFunc func(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	cancelBookingFunc    func(ctx context.Context, bookingID, userID uuid.UUID) (*domain.Booking, error)
}

func (m *mockBookingRepository) BookSlot(
	ctx context.Context,
	userID,
	slotID uuid.UUID,
	conferenceLink *string,
) (*domain.Booking, error) {
	return m.bookSlotFunc(ctx, userID, slotID, conferenceLink)
}

func (m *mockBookingRepository) ListAll(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	return m.listAllFunc(ctx, page, pageSize)
}

func (m *mockBookingRepository) ListUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	return m.listUserBookingsFunc(ctx, userID)
}

func (m *mockBookingRepository) CancelBooking(ctx context.Context, bookingID, userID uuid.UUID) (*domain.Booking, error) {
	return m.cancelBookingFunc(ctx, bookingID, userID)
}

func TestBookingsUsecase_BookSlot(t *testing.T) {
	userID := uuid.New()
	slotID := uuid.New()

	tests := []struct {
		name             string
		cmd              *command.CreateBookingCommand
		mockBookSlotFunc func(ctx context.Context, userID, slotID uuid.UUID, conferenceLink *string) (*domain.Booking, error)
		expectedBooking  *domain.Booking
		expectedErr      error
	}{
		{
			name: "successful booking",
			cmd: &command.CreateBookingCommand{
				UserID:               userID,
				SlotID:               slotID,
				CreateConferenceLink: true,
			},
			mockBookSlotFunc: func(ctx context.Context, uID, sID uuid.UUID, confLink *string) (*domain.Booking, error) {
				if uID == userID && sID == slotID {
					conferenceLink := confLink
					return &domain.Booking{
						ID:             uuid.New(),
						SlotID:         slotID,
						UserID:         userID,
						Status:         domain.ActiveBookingStatus,
						ConferenceLink: conferenceLink,
					}, nil
				}
				return nil, errors.New("unexpected")
			},
			expectedBooking: &domain.Booking{
				SlotID:         slotID,
				UserID:         userID,
				Status:         domain.ActiveBookingStatus,
				ConferenceLink: nil,
			},
			expectedErr: nil,
		},
		{
			name: "slot already booked",
			cmd: &command.CreateBookingCommand{
				UserID:               userID,
				SlotID:               slotID,
				CreateConferenceLink: false,
			},
			mockBookSlotFunc: func(ctx context.Context, uID, sID uuid.UUID, confLink *string) (*domain.Booking, error) {
				return nil, postgres.ErrSlotAlreadyBooked
			},
			expectedBooking: nil,
			expectedErr:     ErrSlotAlreadyBooked,
		},
		{
			name: "booking time passed",
			cmd: &command.CreateBookingCommand{
				UserID:               userID,
				SlotID:               slotID,
				CreateConferenceLink: false,
			},
			mockBookSlotFunc: func(ctx context.Context, uID, sID uuid.UUID, confLink *string) (*domain.Booking, error) {
				return nil, postgres.ErrBookingTimePassed
			},
			expectedBooking: nil,
			expectedErr:     ErrBookingTimePassed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockBookingRepository{bookSlotFunc: tt.mockBookSlotFunc}
			uc := &BookingsUsecase{repo: mockRepo}

			result, err := uc.BookSlot(tt.cmd)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err.Error() != tt.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if result == nil {
					t.Fatal("expected booking, got nil")
				}
				if result.SlotID != tt.expectedBooking.SlotID {
					t.Errorf("expected slot ID %v, got %v", tt.expectedBooking.SlotID, result.SlotID)
				}
				if result.UserID != tt.expectedBooking.UserID {
					t.Errorf("expected user ID %v, got %v", tt.expectedBooking.UserID, result.UserID)
				}
				if result.Status != tt.expectedBooking.Status {
					t.Errorf("expected status %v, got %v", tt.expectedBooking.Status, result.Status)
				}
			}
		})
	}
}

func TestBookingsUsecase_ListUserBookings(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name                     string
		cmd                      *command.ListUserBookingsCommand
		mockListUserBookingsFunc func(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
		expectedBookings         []domain.Booking
		expectedErr              error
	}{
		{
			name: "user has bookings",
			cmd:  &command.ListUserBookingsCommand{UserID: userID},
			mockListUserBookingsFunc: func(ctx context.Context, uID uuid.UUID) ([]domain.Booking, error) {
				if uID == userID {
					return []domain.Booking{{ID: uuid.New(), SlotID: uuid.New(), UserID: userID, Status: domain.ActiveBookingStatus}}, nil
				}
				return nil, nil
			},
			expectedBookings: []domain.Booking{{UserID: userID, Status: domain.ActiveBookingStatus}},
			expectedErr:      nil,
		},
		{
			name: "repo error",
			cmd:  &command.ListUserBookingsCommand{UserID: userID},
			mockListUserBookingsFunc: func(ctx context.Context, uID uuid.UUID) ([]domain.Booking, error) {
				return nil, errors.New("repo error")
			},
			expectedBookings: nil,
			expectedErr:      errors.New("repo error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockBookingRepository{listUserBookingsFunc: tt.mockListUserBookingsFunc}
			uc := &BookingsUsecase{repo: mockRepo}

			result, err := uc.ListUserBookings(tt.cmd)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err.Error() != tt.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if len(result) != len(tt.expectedBookings) {
					t.Fatalf("expected %d bookings, got %d", len(tt.expectedBookings), len(result))
				}
				for i, booking := range result {
					if booking.UserID != tt.expectedBookings[i].UserID {
						t.Errorf("booking %d: expected user ID %v, got %v", i, tt.expectedBookings[i].UserID, booking.UserID)
					}
					if booking.Status != tt.expectedBookings[i].Status {
						t.Errorf("booking %d: expected status %v, got %v", i, tt.expectedBookings[i].Status, booking.Status)
					}
				}
			}
		})
	}
}

func TestBookingsUsecase_CancelUserBooking(t *testing.T) {
	userID := uuid.New()
	bookingID := uuid.New()

	tests := []struct {
		name                  string
		cmd                   *command.CancelUserBookingCommand
		mockCancelBookingFunc func(ctx context.Context, bookingID, userID uuid.UUID) (*domain.Booking, error)
		expectedBooking       *domain.Booking
		expectedErr           error
	}{
		{
			name: "successful cancellation",
			cmd:  &command.CancelUserBookingCommand{UserID: userID, BookingID: bookingID},
			mockCancelBookingFunc: func(ctx context.Context, bID, uID uuid.UUID) (*domain.Booking, error) {
				if bID == bookingID && uID == userID {
					return &domain.Booking{ID: bookingID, UserID: userID, Status: domain.CancelledBookingStatus}, nil
				}
				return nil, errors.New("unexpected")
			},
			expectedBooking: &domain.Booking{ID: bookingID, UserID: userID, Status: domain.CancelledBookingStatus},
			expectedErr:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockBookingRepository{cancelBookingFunc: tt.mockCancelBookingFunc}
			uc := &BookingsUsecase{repo: mockRepo}

			result, err := uc.CancelUserBooking(tt.cmd)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err.Error() != tt.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if result == nil {
					t.Fatal("expected booking, got nil")
				}
				if result.ID != tt.expectedBooking.ID {
					t.Errorf("expected booking ID %v, got %v", tt.expectedBooking.ID, result.ID)
				}
				if result.UserID != tt.expectedBooking.UserID {
					t.Errorf("expected user ID %v, got %v", tt.expectedBooking.UserID, result.UserID)
				}
				if result.Status != tt.expectedBooking.Status {
					t.Errorf("expected status %v, got %v", tt.expectedBooking.Status, result.Status)
				}
			}
		})
	}
}

func TestBookingsUsecase_ListBookings(t *testing.T) {
	tests := []struct {
		name             string
		cmd              *command.ListBookingsCommand
		mockListAllFunc  func(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
		expectedBookings []domain.Booking
		expectedTotal    int
		expectedErr      error
	}{
		{
			name: "successful list bookings",
			cmd:  &command.ListBookingsCommand{Page: 1, PageSize: 10},
			mockListAllFunc: func(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
				if page == 1 && pageSize == 10 {
					return []domain.Booking{{ID: uuid.New(), Status: domain.ActiveBookingStatus}}, 1, nil
				}
				return nil, 0, errors.New("unexpected")
			},
			expectedBookings: []domain.Booking{{Status: domain.ActiveBookingStatus}},
			expectedTotal:    1,
			expectedErr:      nil,
		},
		{
			name: "repo error",
			cmd:  &command.ListBookingsCommand{Page: 1, PageSize: 10},
			mockListAllFunc: func(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
				return nil, 0, errors.New("repo error")
			},
			expectedBookings: nil,
			expectedTotal:    0,
			expectedErr:      errors.New("repo error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockBookingRepository{listAllFunc: tt.mockListAllFunc}
			uc := &BookingsUsecase{repo: mockRepo}

			result, total, err := uc.ListBookings(tt.cmd)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err.Error() != tt.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if len(result) != len(tt.expectedBookings) {
					t.Fatalf("expected %d bookings, got %d", len(tt.expectedBookings), len(result))
				}
				if total != tt.expectedTotal {
					t.Errorf("expected total %d, got %d", tt.expectedTotal, total)
				}
				for i, booking := range result {
					if booking.Status != tt.expectedBookings[i].Status {
						t.Errorf("booking %d: expected status %v, got %v", i, tt.expectedBookings[i].Status, booking.Status)
					}
				}
			}
		})
	}
}
