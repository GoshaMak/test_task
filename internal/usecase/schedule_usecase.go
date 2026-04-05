package usecase

import (
	"context"

	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/samber/do/v2"
)

type ScheduleUsecase struct {
	schRepo  repository.ScheduleRepository
	roomRepo repository.RoomRepository
	slotRepo repository.SlotRepository
}

func NewScheduleUsecase(i do.Injector) (*ScheduleUsecase, error) {
	return &ScheduleUsecase{
		schRepo:  do.MustInvoke[repository.ScheduleRepository](i),
		roomRepo: do.MustInvoke[repository.RoomRepository](i),
		slotRepo: do.MustInvoke[repository.SlotRepository](i),
	}, nil
}

func (uc *ScheduleUsecase) CreateSchedule(
	cmd *command.CreateScheduleCommand,
) error {
	sch, err := domain.NewSchedule(
		cmd.ID,
		cmd.RoomID,
		cmd.DaysOfWeek,
		cmd.StartTime,
		cmd.EndTime,
	)
	if err != nil {
		return err
	}

	ok, err := uc.roomRepo.Exists(context.Background(), cmd.RoomID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrRoomNotFound
	}

	exists, err := uc.schRepo.ExistByRoomID(context.Background(), cmd.RoomID)
	if err != nil {
		return err
	}
	if exists {
		return ErrScheduleAlreadyExists
	}

	if err := uc.schRepo.Save(context.Background(), sch); err != nil {
		return err
	}

	// go func() {
	// 	if err := uc.slotRepo.CreateSlotsInRange(
	// 		context.Background(),
	// 		cmd.RoomID,
	// 		time.Now().UTC(),
	// 		cmd.Date.Add(24*time.Hour)); err != nil {
	// 		slog.Info("schedule_usecase.CreateSchedule", "msg", "failed to create slots", "err", err)
	// 	}
	// }()

	return nil
}
