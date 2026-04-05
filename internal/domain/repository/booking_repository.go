package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
)

type BookingRepository interface {
	BookSlot(
		ctx context.Context,
		userID,
		slotID uuid.UUID,
		conferenceLink *string,
	) (*domain.Booking, error)

	ListAll(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)

	ListUserBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)

	CancelBooking(ctx context.Context, bookingID, userID uuid.UUID) (*domain.Booking, error)
}
