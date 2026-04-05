package usecase

import (
	"context"
	"errors"

	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain/repository"
	"github.com/internships-backend/test-backend-GoshaMak/internal/postgres"
	"github.com/samber/do/v2"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	repo repository.UserRepository
}

func NewAuthUsecase(i do.Injector) (*AuthUsecase, error) {
	return &AuthUsecase{
		repo: do.MustInvoke[repository.UserRepository](i),
	}, nil
}

func (uc *AuthUsecase) RegisterUser(
	cmd *command.RegisterUserCommand,
) (*domain.User, error) {
	user, err := domain.NewUser(cmd.Email, cmd.Password, cmd.Role)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.Save(context.Background(), user); err != nil {
		if errors.Is(err, postgres.ErrEmailAlreadyExists) {
			return nil, ErrEmailAlreadyRegistered
		}
		return nil, err
	}
	return user, nil
}

func (uc *AuthUsecase) RegisterDummyUser(
	cmd *command.RegisterDummyUserCommand,
) (*domain.User, error) {
	dummy, err := domain.NewUserWithID(cmd.ID, cmd.Email, cmd.Password, cmd.Role)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.Save(context.Background(), dummy); err != nil {
		if errors.Is(err, postgres.ErrEmailAlreadyExists) {
			return nil, ErrEmailAlreadyRegistered
		}
		return nil, err
	}
	return dummy, nil
}

func (uc *AuthUsecase) Login(
	cmd *command.LoginCommand,
) (*domain.User, error) {
	user, err := uc.repo.GetUser(context.Background(), cmd.Email, cmd.Password)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(cmd.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}
