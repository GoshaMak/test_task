package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
)

type ScheduleRepository interface {
	Save(ctx context.Context, sch *domain.Schedule) error

	Exist(ctx context.Context, id uuid.UUID) (domain.Schedule, error)

	ExistByRoomID(ctx context.Context, roomID uuid.UUID) (bool, error)
}
