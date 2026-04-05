package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
)

type SlotRepository interface {
	CreateSlotsInRange(
		ctx context.Context,
		roomID uuid.UUID,
		from, to time.Time,
	) error

	GetSlots(
		ctx context.Context,
		roomID uuid.UUID,
		date time.Time,
	) ([]domain.Slot, error)
}
