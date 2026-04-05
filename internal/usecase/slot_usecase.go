package usecase

import (
	"context"
	"time"

	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/samber/do/v2"
)

type SlotUsecase struct {
	slotRepo repository.SlotRepository
	roomRepo repository.RoomRepository
}

func NewSlotUsecase(i do.Injector) (*SlotUsecase, error) {
	return &SlotUsecase{
		slotRepo: do.MustInvoke[repository.SlotRepository](i),
		roomRepo: do.MustInvoke[repository.RoomRepository](i),
	}, nil
}

func (uc *SlotUsecase) ListSlots(
	cmd *command.ListAvailableSlotsCommand,
) ([]domain.Slot, error) {
	ok, err := uc.roomRepo.Exists(context.Background(), cmd.RoomID)
	if err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrRoomNotFound
	}

	if err := uc.slotRepo.CreateSlotsInRange(
		context.Background(),
		cmd.RoomID,
		time.Now().UTC(),
		cmd.Date.Add(24*time.Hour)); err != nil {
		return nil, err
	}

	slots, err := uc.slotRepo.GetSlots(
		context.Background(),
		cmd.RoomID,
		cmd.Date,
	)
	if err != nil {
		return nil, err
	}

	return slots, nil
}
