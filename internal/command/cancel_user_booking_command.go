package command

import (
	"fmt"

	"github.com/google/uuid"
)

type CancelUserBookingCommand struct {
	UserID    uuid.UUID
	BookingID uuid.UUID
}

func NewCancelUserBookingCommand(
	userID any,
	bookingID uuid.UUID,
) (*CancelUserBookingCommand, error) {
	id, ok := userID.(uuid.UUID)
	if !ok {
		return nil, fmt.Errorf("invalid user id")
	}

	return &CancelUserBookingCommand{
		UserID:    id,
		BookingID: bookingID,
	}, nil
}
