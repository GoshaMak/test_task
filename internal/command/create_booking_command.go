package command

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
)

type CreateBookingCommand struct {
	UserID               uuid.UUID
	SlotID               uuid.UUID
	CreateConferenceLink bool
}

func NewCreateBookingCommand(
	userID any,
	req *dto.CreateBookingRequest,
) (*CreateBookingCommand, error) {
	userIDObj, ok := userID.(uuid.UUID)
	if !ok {
		return nil, fmt.Errorf("invalid user id")
	}

	return &CreateBookingCommand{
		UserID:               userIDObj,
		SlotID:               req.SlotID,
		CreateConferenceLink: req.CreateConferenceLink,
	}, nil
}
