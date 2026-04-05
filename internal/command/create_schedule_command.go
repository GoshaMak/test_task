package command

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
)

type CreateScheduleCommand struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []common.Weekday
	StartTime  common.TimeHHMM
	EndTime    common.TimeHHMM
}

func NewCreateScheduleCommand(
	roomID string,
	req *dto.ScheduleDTO,
) (*CreateScheduleCommand, error) {
	roomID_, err := uuid.Parse(roomID)
	if err != nil {
		return nil, err
	}

	if roomID_ != req.RoomID {
		return nil, fmt.Errorf("room id's not the same")
	}

	days := make([]common.Weekday, 0, 7)
	for i := range len(req.DaysOfWeek) {
		day, err := common.NewWeekday(req.DaysOfWeek[i])
		if err != nil {
			return nil, err
		}
		if !slices.Contains(days, day) {
			days = append(days, day)
		}
	}

	start, err := common.ParseTimeHHMM(req.StartTime)
	if err != nil {
		return nil, err
	}

	end, err := common.ParseTimeHHMM(req.EndTime)
	if err != nil {
		return nil, err
	}

	return &CreateScheduleCommand{
		ID:         req.ID,
		RoomID:     roomID_,
		DaysOfWeek: days,
		StartTime:  start,
		EndTime:    end,
	}, nil
}
