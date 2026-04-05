package command

import (
	"fmt"

	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
)

type CreateRoomCommand struct {
	Name        string
	Description *string
	Capacity    *int
}

func NewCreateRoomCommand(req *dto.CreateRoomRequest) (*CreateRoomCommand, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("empty name")
	}
	if req.Capacity != nil && *req.Capacity < 0 {
		return nil, fmt.Errorf("negative capacity")
	}
	return &CreateRoomCommand{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
	}, nil
}
