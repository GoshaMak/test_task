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

type roomRepository struct {
	pool *pgxpool.Pool
}

func NewRoomRepository(i do.Injector) (repository.RoomRepository, error) {
	pool, err := do.Invoke[*pgxpool.Pool](i)
	if err != nil {
		slog.Debug("user repo", "err", err)
		return nil, err
	}
	return &roomRepository{
		pool: pool,
	}, nil
}

func (r *roomRepository) Save(
	ctx context.Context,
	room *domain.Room,
) error {
	query := `
		insert into rooms (id, name, description, capacity, created_at)
		values ($1, $2, $3, $4, $5)
	`
	_, err := r.pool.Exec(ctx, query,
		room.ID,
		room.Name,
		room.Description,
		room.Capacity,
		room.CreatedAt,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *roomRepository) ListAllRooms(ctx context.Context) ([]domain.Room, error) {
	query := `
		select id, name, description, capacity, created_at
		from rooms
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []domain.Room
	for rows.Next() {
		var (
			id          uuid.UUID
			name        string
			description *string
			capacity    *int
			createdAt   time.Time
		)

		if err := rows.Scan(&id, &name, &description, &capacity, &createdAt); err != nil {
			return nil, err
		}

		rooms = append(rooms, domain.Room{
			ID:          id,
			Name:        name,
			Description: description,
			Capacity:    capacity,
			CreatedAt:   createdAt,
		})
	}

	return rooms, rows.Err()
}

func (r *roomRepository) Exists(
	ctx context.Context,
	id uuid.UUID,
) (bool, error) {
	query := `
		select exists(select 1 from rooms where id = $1)
	`

	var exists bool
	err := r.pool.QueryRow(ctx, query, id.String()).Scan(&exists)

	return exists, err
}
