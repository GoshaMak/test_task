package postgres

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/do/v2"
)

type bookingRepository struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(i do.Injector) (repository.BookingRepository, error) {
	pool, err := do.Invoke[*pgxpool.Pool](i)
	if err != nil {
		slog.Debug("user repo", "err", err)
		return nil, err
	}
	return &bookingRepository{
		pool: pool,
	}, nil
}

func (r *bookingRepository) BookSlot(
	ctx context.Context,
	userID,
	slotID uuid.UUID,
	conferenceLink *string,
) (*domain.Booking, error) {
	slotCheckQuery := `
		select start_time from slots 
		where id = $1
	`
	var startTime time.Time
	err := r.pool.QueryRow(ctx, slotCheckQuery, slotID.String()).Scan(&startTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSlotNotFound
		}
		return nil, err
	}

	now := time.Now()
	if startTime.Before(now) {
		return nil, ErrBookingTimePassed
	}

	checkQuery := `
		select exists(
			select 1 from bookings 
			where slot_id = $1 and is_active = true
		)
	`
	var exists bool
	err = r.pool.QueryRow(ctx, checkQuery, slotID).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrSlotAlreadyBooked
	}

	query := `
		insert into bookings (id, slot_id, user_id, is_active, conference_link, created_at)
		values ($1, $2, $3, $4, $5, $6)
		returning id, slot_id, user_id, is_active, conference_link, created_at
	`

	var (
		id        uuid.UUID
		slotIDv   uuid.UUID
		userIDv   uuid.UUID
		isActive  bool
		confLink  *string
		createdAt time.Time
	)

	err = r.pool.QueryRow(ctx, query,
		uuid.New(),
		slotID,
		userID,
		true,
		conferenceLink,
		time.Now(),
	).Scan(&id, &slotIDv, &userIDv, &isActive, &confLink, &createdAt)
	if err != nil {
		return nil, err
	}

	booking := &domain.Booking{
		ID:             id,
		SlotID:         slotIDv,
		UserID:         userIDv,
		Status:         domain.NewBookingStatus(isActive),
		ConferenceLink: confLink,
		CreatedAt:      createdAt,
	}

	return booking, nil
}

func (r *bookingRepository) ListAll(
	ctx context.Context,
	page,
	pageSize int,
) ([]domain.Booking, int, error) {
	countQuery := `select count(*) from bookings`
	var total int
	err := r.pool.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := `
		select id, slot_id, user_id, is_active, conference_link, created_at
		from bookings
		order by created_at desc
		limit $1 offset $2
	`

	rows, err := r.pool.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var (
			id             uuid.UUID
			slotID         uuid.UUID
			userID         uuid.UUID
			isActive       bool
			conferenceLink *string
			createdAt      time.Time
		)
		if err := rows.Scan(&id, &slotID, &userID, &isActive, &conferenceLink, &createdAt); err != nil {
			return nil, 0, err
		}

		booking := domain.Booking{
			ID:             id,
			SlotID:         slotID,
			UserID:         userID,
			Status:         domain.NewBookingStatus(isActive),
			ConferenceLink: conferenceLink,
			CreatedAt:      createdAt,
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}

func (r *bookingRepository) ListUserBookings(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.Booking, error) {
	query := `
		select b.id, b.slot_id, b.user_id, b.is_active, b.conference_link, b.created_at
		from bookings b
				join slots s on b.slot_id = s.id
		where b.user_id = $1
		and s.start_time >= current_timestamp
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var (
			id             uuid.UUID
			slotID         uuid.UUID
			userIDv        uuid.UUID
			isActive       bool
			conferenceLink *string
			createdAt      time.Time
		)
		if err := rows.Scan(&id, &slotID, &userIDv, &isActive, &conferenceLink, &createdAt); err != nil {
			return nil, err
		}

		booking := domain.Booking{
			ID:             id,
			SlotID:         slotID,
			UserID:         userIDv,
			Status:         domain.NewBookingStatus(isActive),
			ConferenceLink: conferenceLink,
			CreatedAt:      createdAt,
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (r *bookingRepository) CancelBooking(
	ctx context.Context,
	bookingID, userID uuid.UUID,
) (*domain.Booking, error) {
	checkQuery := `
		select id, slot_id, user_id, is_active, conference_link, created_at
		from bookings
		where id = $1
	`

	var (
		id             uuid.UUID
		slotID         uuid.UUID
		userIDv        uuid.UUID
		isActive       bool
		conferenceLink *string
		createdAt      time.Time
	)

	err := r.pool.QueryRow(ctx, checkQuery, bookingID).
		Scan(&id, &slotID, &userIDv, &isActive, &conferenceLink, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}

	if userIDv != userID {
		return nil, ErrBookingForbidden
	}

	booking := &domain.Booking{
		ID:             id,
		SlotID:         slotID,
		UserID:         userIDv,
		Status:         domain.NewBookingStatus(isActive),
		ConferenceLink: conferenceLink,
		CreatedAt:      createdAt,
	}

	updateQuery := `
		update bookings
		set is_active = false
		where id = $1
	`

	_, err = r.pool.Exec(ctx, updateQuery, bookingID)
	if err != nil {
		return nil, err
	}

	booking.Status = domain.CancelledBookingStatus

	return booking, nil
}
