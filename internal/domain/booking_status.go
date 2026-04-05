package domain

import (
	"fmt"
)

type BookingStatus int

const (
	ActiveBookingStatus BookingStatus = iota
	CancelledBookingStatus
)

func NewBookingStatus(active bool) BookingStatus {
	if active {
		return ActiveBookingStatus
	}
	return CancelledBookingStatus
}

func (s BookingStatus) String() string {
	return [2]string{"active", "cancelled"}[s]
}

func ParseBookingStatus(s string) (BookingStatus, error) {
	switch s {
	case "active":
		return BookingStatus(0), nil
	case "cancelled":
		return BookingStatus(1), nil
	default:
		return -1, fmt.Errorf("invalid booking status")
	}
}
