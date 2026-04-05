package domain

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
)

type Schedule struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []common.Weekday
	StartTime  common.TimeHHMM
	EndTime    common.TimeHHMM
}

func NewSchedule(
	id uuid.UUID,
	roomID uuid.UUID,
	daysOfWeek []common.Weekday,
	startTime common.TimeHHMM,
	endTime common.TimeHHMM,
) (*Schedule, error) {
	if id == roomID {
		return nil, fmt.Errorf("id and room id the same")
	}

	for _, day := range daysOfWeek {
		if err := day.Validate(); err != nil {
			return nil, fmt.Errorf("invalid day of week")
		}
	}

	if startTime.After(endTime) {
		return nil, fmt.Errorf("end after start")
	}

	// if endTime.TotalMinutes()-startTime.TotalMinutes() < 30 {
	// 	return nil, fmt.Errorf("can't fit any slot") // is it necessary?
	// }

	return &Schedule{
		ID:         id,
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}, nil
}
