package dto

import (
	"time"

	"github.com/google/uuid"
)

type SlotDTO struct {
	ID     uuid.UUID `json:"id"`
	RoomID uuid.UUID `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type ListSlotsResponse struct {
	Slots []SlotDTO `json:"slots"`
}
