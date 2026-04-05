package postgres

import "errors"

var (
	ErrSlotNotFound            = errors.New("slot not found")
	ErrBookingTimePassed       = errors.New("booking time has passed")
	ErrSlotAlreadyBooked       = errors.New("slot is already booked")
	ErrBookingNotFound         = errors.New("booking not found")
	ErrBookingAlreadyCancelled = errors.New("booking already cancelled")
	ErrBookingForbidden        = errors.New("forbidden to cancel this booking")
	ErrUserNotFound            = errors.New("user not found")
	ErrEmailAlreadyExists      = errors.New("email already exists")
)
