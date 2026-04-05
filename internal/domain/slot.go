package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Start  time.Time
	End    time.Time
}

func NewSlot(
	roomID uuid.UUID,
	start time.Time,
	end time.Time,
) (*Slot, error) {
	if start.Compare(end) >= 0 {
		return nil, fmt.Errorf("start after end")
	}
	if end.Sub(start).Minutes() != 30 {
		return nil, fmt.Errorf("slot can take only 30 minutes")
	}
	return &Slot{
		ID:     uuid.New(),
		RoomID: roomID,
		Start:  start,
		End:    end,
	}, nil
}
