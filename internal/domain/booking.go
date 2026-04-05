package domain

import (
	"time"

	"github.com/google/uuid"
)

type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         BookingStatus
	ConferenceLink *string
	CreatedAt      time.Time
}

func NewBooking() (*Booking, error) {
	return nil, nil
}
