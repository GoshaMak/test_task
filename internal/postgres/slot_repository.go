package postgres

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/do/v2"
)

type slotRepository struct {
	pool *pgxpool.Pool
}

func NewSlotRepository(i do.Injector) (repository.SlotRepository, error) {
	pool, err := do.Invoke[*pgxpool.Pool](i)
	if err != nil {
		slog.Debug("user repo", "err", err)
		return nil, err
	}
	return &slotRepository{
		pool: pool,
	}, nil
}

func ceilMinute(t time.Time) time.Time {
	if t.Second() == 0 && t.Nanosecond() == 0 {
		return t
	}
	return t.Truncate(time.Minute).Add(time.Minute)
}

func (r *slotRepository) CreateSlotsInRange(
	ctx context.Context,
	roomID uuid.UUID,
	from, to time.Time,
) error {
	if to.Before(from) {
		return nil
	}

	maxEndQuery := `
		select max(end_time)
		from slots
		where room_id = $1
		  and start_time >= $2
		  and end_time < $3
	`

	var latestEnd *time.Time
	if err := r.pool.QueryRow(ctx, maxEndQuery,
		roomID.String(),
		from,
		to).Scan(&latestEnd); err != nil {
		return err
	}
	if latestEnd != nil && latestEnd.After(from) {
		from = *latestEnd
	}

	query := `
		insert into slots (id, room_id, start_time, end_time)
		values ($1, $2, $3, $4)
	`

	from = ceilMinute(from) // 14:01:02 -> 14:02:00
	cur := from
	for cur.Add(30*time.Minute).Before(to) || cur.Add(30*time.Minute).Equal(to) {
		slotEnd := cur.Add(30 * time.Minute)
		_, err := r.pool.Exec(ctx, query,
			uuid.New(),
			roomID,
			cur,
			slotEnd,
		)
		if err != nil {
			return err
		}

		cur = cur.Add(30 * time.Minute)
	}

	return nil
}

func (r *slotRepository) GetSlots(
	ctx context.Context,
	roomID uuid.UUID,
	date time.Time,
) ([]domain.Slot, error) {
	op := "slotRepository.GetSlots"

	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour).UTC()

	slog.Debug(op, "start", startOfDay)
	slog.Debug(op, "end", endOfDay)

	query := `
		select id, room_id, start_time, end_time
		from slots
		where room_id = $1
			and start_time >= $2
			and end_time < $3
	`

	rows, err := r.pool.Query(ctx, query,
		roomID.String(),
		startOfDay,
		endOfDay,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []domain.Slot
	for rows.Next() {
		var (
			id      uuid.UUID
			roomID_ uuid.UUID
			start   time.Time
			end     time.Time
		)
		if err := rows.Scan(&id, &roomID_, &start, &end); err != nil {
			return nil, err
		}

		slots = append(slots, domain.Slot{
			ID:     id,
			RoomID: roomID_,
			Start:  start,
			End:    end,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}
