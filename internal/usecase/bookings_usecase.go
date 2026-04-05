package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/internships-backend/test-backend-GoshaMak/internal/postgres"
	"github.com/samber/do/v2"
)

type BookingsUsecase struct {
	repo repository.BookingRepository
}

func NewBookingsUsecase(i do.Injector) (*BookingsUsecase, error) {
	return &BookingsUsecase{
		repo: do.MustInvoke[repository.BookingRepository](i),
	}, nil
}

func mockCreateConferenceLink() (string, error) {
	if rand.IntN(100) < 20 {
		return "", errors.New("server error")
	}
	return fmt.Sprintf("https://conferenceLink.com/%s", uuid.New().String()[:8]), nil
}

func (uc *BookingsUsecase) BookSlot(
	cmd *command.CreateBookingCommand,
) (*domain.Booking, error) {
	var conferenceLink *string
	if cmd.CreateConferenceLink {
		link, err := mockCreateConferenceLink()
		if err != nil {
			slog.Info("server resp", "err", err)
		} else {
			conferenceLink = &link
		}
	}

	booking, err := uc.repo.BookSlot(
		context.Background(),
		cmd.UserID,
		cmd.SlotID,
		conferenceLink,
	)
	if err != nil {
		if errors.Is(err, postgres.ErrSlotNotFound) {
			return nil, ErrSlotNotFound
		}
		if errors.Is(err, postgres.ErrBookingTimePassed) {
			return nil, ErrBookingTimePassed
		}
		if errors.Is(err, postgres.ErrSlotAlreadyBooked) {
			return nil, ErrSlotAlreadyBooked
		}
		return nil, err
	}

	return booking, nil
}

func (uc *BookingsUsecase) ListBookings(
	cmd *command.ListBookingsCommand,
) ([]domain.Booking, int, error) {
	bookings, total, err := uc.repo.ListAll(context.Background(), cmd.Page, cmd.PageSize)
	if err != nil {
		return nil, 0, err
	}
	return bookings, total, nil
}

func (uc *BookingsUsecase) ListUserBookings(
	cmd *command.ListUserBookingsCommand,
) ([]domain.Booking, error) {
	bookings, err := uc.repo.ListUserBookings(context.Background(), cmd.UserID)
	if err != nil {
		return nil, err
	}
	return bookings, nil
}

func (uc *BookingsUsecase) CancelUserBooking(
	cmd *command.CancelUserBookingCommand,
) (*domain.Booking, error) {
	booking, err := uc.repo.CancelBooking(context.Background(), cmd.BookingID, cmd.UserID)
	if err != nil {
		if errors.Is(err, postgres.ErrBookingNotFound) {
			return nil, ErrBookingNotFound
		}
		if errors.Is(err, postgres.ErrBookingForbidden) {
			return nil, ErrBookingForbidden
		}
		if errors.Is(err, postgres.ErrBookingAlreadyCancelled) {
			return nil, ErrBookingAlreadyCancelled
		}
		if errors.Is(err, postgres.ErrSlotNotFound) {
			return nil, ErrSlotNotFound
		}
		return nil, err
	}
	return booking, nil
}
