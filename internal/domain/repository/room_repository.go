package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
)

type RoomRepository interface {
	Save(ctx context.Context, room *domain.Room) error

	ListAllRooms(ctx context.Context) ([]domain.Room, error)

	Exists(ctx context.Context, id uuid.UUID) (bool, error)
}
