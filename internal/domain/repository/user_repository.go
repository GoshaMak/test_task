package repository

import (
	"context"

	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
)

type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error

	GetUser(ctx context.Context, email, password string) (*domain.User, error)
}
