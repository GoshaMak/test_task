package command

import (
	"fmt"

	"github.com/google/uuid"
)

type ListUserBookingsCommand struct {
	UserID uuid.UUID
}

func NewListUserBookingsCommand(
	userID any,
) (*ListUserBookingsCommand, error) {
	uid, ok := userID.(uuid.UUID)
	if !ok {
		return nil, fmt.Errorf("invalid user id")
	}

	return &ListUserBookingsCommand{
		UserID: uid,
	}, nil
}
