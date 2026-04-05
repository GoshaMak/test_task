package dto

type ListMyBookingsResponse struct {
	Bookings []BookingDTO `json:"bookings"`
}
