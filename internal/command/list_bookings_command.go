package command

import "fmt"

type ListBookingsCommand struct {
	Page     int
	PageSize int
}

func NewListBookingsCommand(page, pageSize int) (*ListBookingsCommand, error) {
	if page < 1 {
		return nil, fmt.Errorf("invalid page")
	}

	if pageSize < 1 || pageSize > 100 {
		return nil, fmt.Errorf("invalid page size")
	}

	return &ListBookingsCommand{
		Page:     page,
		PageSize: pageSize,
	}, nil
}
