package usecase

import "errors"

var (
	ErrUserNotFound            = errors.New("user not found")
	ErrInvalidCredentials      = errors.New("invalid credentials")
	ErrEmailAlreadyRegistered  = errors.New("email already registered")
	ErrSlotNotFound            = errors.New("slot not found")
	ErrBookingTimePassed       = errors.New("booking time has passed")
	ErrSlotAlreadyBooked       = errors.New("slot is already booked")
	ErrBookingNotFound         = errors.New("booking not found")
	ErrBookingAlreadyCancelled = errors.New("booking already cancelled")
	ErrBookingForbidden        = errors.New("forbidden to cancel this booking")
	ErrRoomNotFound            = errors.New("room not found")
	ErrScheduleAlreadyExists   = errors.New("schedule already exists")
)
