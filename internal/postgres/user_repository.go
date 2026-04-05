package postgres

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/do/v2"
)

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(i do.Injector) (repository.UserRepository, error) {
	pool, err := do.Invoke[*pgxpool.Pool](i)
	if err != nil {
		slog.Debug("user repo", "err", err)
		return nil, err
	}
	return &userRepository{
		pool: pool,
	}, nil
}

func (r *userRepository) Save(
	ctx context.Context,
	user *domain.User,
) error {
	query := `
		insert into users (id, email, is_admin, password, created_at)
		values ($1, $2, $3, $4, $5)
	`

	isAdmin := false
	if user.Role == common.AdminRole {
		isAdmin = true
	}

	_, err := r.pool.Exec(ctx, query,
		user.ID,
		user.Email.String(),
		isAdmin,
		user.Password.String(),
		user.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmailAlreadyExists
		}
		if strings.Contains(err.Error(), "duplicate key") ||
			strings.Contains(err.Error(), "23505") {
			return ErrEmailAlreadyExists
		}
		return err
	}

	return nil
}

func (r *userRepository) GetUser(
	ctx context.Context,
	email,
	password string,
) (*domain.User, error) {
	var (
		id         uuid.UUID
		emailStr   string
		isAdmin    bool
		hashedPswd string
		createdAt  time.Time
	)

	query := `
		select id, email, is_admin, password, created_at
		from users
		where email = $1
	`

	err := r.pool.QueryRow(ctx, query, email).
		Scan(&id, &emailStr, &isAdmin, &hashedPswd, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	emailObj, _ := common.NewEmail(emailStr)
	passwordObj, _ := common.NewPassword(hashedPswd)

	role := common.UserRole
	if isAdmin {
		role = common.AdminRole
	}

	user := &domain.User{
		ID:        id,
		Email:     emailObj,
		Password:  passwordObj,
		Role:      role,
		CreatedAt: createdAt,
	}

	return user, nil
}
