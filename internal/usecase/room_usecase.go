package usecase

import (
	"context"

	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/samber/do/v2"
)

type RoomUsecase struct {
	repo repository.RoomRepository
}

func NewRoomsUsecase(i do.Injector) (*RoomUsecase, error) {
	return &RoomUsecase{
		repo: do.MustInvoke[repository.RoomRepository](i),
	}, nil
}

func (uc *RoomUsecase) CreateRoom(
	cmd *command.CreateRoomCommand,
) (*domain.Room, error) {
	room, err := domain.NewRoom(cmd.Name, cmd.Description, cmd.Capacity)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(context.Background(), room); err != nil {
		return nil, err
	}
	return room, nil
}

func (uc *RoomUsecase) ListAllRooms() ([]domain.Room, error) {
	rooms, err := uc.repo.ListAllRooms(context.Background())
	if err != nil {
		return nil, err
	}
	return rooms, nil
}
