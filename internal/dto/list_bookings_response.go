package dto

type ListBookingsResponse struct {
	Bookings   []BookingDTO  `json:"bookings"`
	Pagination PaginationDTO `json:"pagination"`
}
