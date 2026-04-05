package postgres

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/do/v2"
)

type scheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(i do.Injector) (repository.ScheduleRepository, error) {
	pool, err := do.Invoke[*pgxpool.Pool](i)
	if err != nil {
		slog.Debug("user repo", "err", err)
		return nil, err
	}
	return &scheduleRepository{
		pool: pool,
	}, nil
}

func (r *scheduleRepository) Save(
	ctx context.Context,
	sch *domain.Schedule,
) error {
	query := `
		insert into schedules (id, room_id, start_time, end_time)
		values ($1, $2, $3, $4)
	`
	_, err := r.pool.Exec(ctx, query,
		sch.ID,
		sch.RoomID,
		sch.StartTime.String(),
		sch.EndTime.String(),
	)
	if err != nil {
		return err
	}

	for _, weekday := range sch.DaysOfWeek {
		weekdayQuery := `
			insert into schedule_weekdays (schedule_id, weekday)
			values ($1, $2)
		`
		_, err := r.pool.Exec(ctx, weekdayQuery, sch.ID, weekday)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *scheduleRepository) Exist(
	ctx context.Context,
	id uuid.UUID,
) (domain.Schedule, error) {
	query := `
		select id, room_id, start_time, end_time
		from schedules
		where id = $1
	`

	var (
		schedID   string
		roomID    string
		startTime string
		endTime   string
	)

	err := r.pool.QueryRow(ctx, query, id.String()).Scan(&schedID, &roomID, &startTime, &endTime)
	if err != nil {
		return domain.Schedule{}, err
	}

	weekdayQuery := `
		select weekday
		from schedule_weekdays
		where schedule_id = $1
		order by weekday
	`

	rows, err := r.pool.Query(ctx, weekdayQuery, id.String())
	if err != nil {
		return domain.Schedule{}, err
	}
	defer rows.Close()

	var daysOfWeek []common.Weekday
	for rows.Next() {
		var weekday int
		if err := rows.Scan(&weekday); err != nil {
			return domain.Schedule{}, err
		}
		daysOfWeek = append(daysOfWeek, common.Weekday(weekday))
	}

	startTimeObj, _ := common.ParseTimeHHMM(startTime)
	endTimeObj, _ := common.ParseTimeHHMM(endTime)

	schedule := domain.Schedule{
		ID:         parseUUID(schedID),
		RoomID:     parseUUID(roomID),
		DaysOfWeek: daysOfWeek,
		StartTime:  startTimeObj,
		EndTime:    endTimeObj,
	}

	return schedule, nil
}

func (r *scheduleRepository) ExistByRoomID(
	ctx context.Context,
	roomID uuid.UUID,
) (bool, error) {
	query := `
		select exists(select 1 from schedules where room_id = $1)
	`

	var exists bool
	err := r.pool.QueryRow(ctx, query, roomID.String()).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
