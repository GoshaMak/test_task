package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Room struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   time.Time
}

func NewRoom(
	name string,
	description *string,
	capacity *int,
) (*Room, error) {
	if name == "" {
		return nil, fmt.Errorf("empty name")
	}

	if capacity != nil && *capacity < 0 {
		return nil, fmt.Errorf("negative capacity")
	}

	return &Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   time.Now(),
	}, nil
}
