package command

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ListAvailableSlotsCommand struct {
	RoomID uuid.UUID
	Date   time.Time
}

const (
	dateLayout string = "2006-01-02"
)

func NewListAvailableSlotsCommand(
	roomID,
	date string,
) (*ListAvailableSlotsCommand, error) {
	id, err := uuid.Parse(roomID)
	if err != nil {
		return nil, fmt.Errorf("invalid room id")
	}

	dateObj, err := time.Parse(dateLayout, date)
	if err != nil {
		return nil, fmt.Errorf("invalid date")
	}

	// NOTE: do i need to validate that date is not in the past?
	// now := time.Now()
	// nowFormatted, err := time.Parse(
	// 	dateLayout,
	// 	fmt.Sprintf("%04d-%02d-%02d", now.Year(), now.Month(), now.Day()),
	// )
	// if nowFormatted.Compare(dateObj) == -1 {
	// 	return nil, fmt.Errorf("asking info abt the past")
	// }

	return &ListAvailableSlotsCommand{
		RoomID: id,
		Date:   dateObj,
	}, nil
}
