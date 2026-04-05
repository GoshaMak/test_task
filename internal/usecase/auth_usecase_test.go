package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/command"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
	"github.com/internships-backend/test-backend-GoshaMak/internal/domain"
	"github.com/internships-backend/test-backend-GoshaMak/internal/postgres"
)

type mockUserRepository struct {
	saveFunc    func(ctx context.Context, user *domain.User) error
	getUserFunc func(ctx context.Context, email, password string) (*domain.User, error)
}

func (m *mockUserRepository) Save(ctx context.Context, user *domain.User) error {
	return m.saveFunc(ctx, user)
}

func (m *mockUserRepository) GetUser(ctx context.Context, email, password string) (*domain.User, error) {
	return m.getUserFunc(ctx, email, password)
}

func TestAuthUsecase_RegisterUser(t *testing.T) {
	tests := []struct {
		name         string
		cmd          *command.RegisterUserCommand
		mockSaveFunc func(ctx context.Context, user *domain.User) error
		expectedUser *domain.User
		expectedErr  error
	}{
		{
			name: "successful registration",
			cmd: &command.RegisterUserCommand{
				Email:    "test@example.com",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: func(ctx context.Context, user *domain.User) error {
				if user.Email.String() == "test@example.com" && user.Role == common.UserRole {
					return nil
				}
				return errors.New("unexpected")
			},
			expectedUser: &domain.User{
				Email: common.Email("test@example.com"),
				Role:  common.UserRole,
			},
			expectedErr: nil,
		},
		{
			name: "invalid email",
			cmd: &command.RegisterUserCommand{
				Email:    "invalid-email",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: nil,
			expectedUser: nil,
			expectedErr:  errors.New("mail: missing '@' or angle-addr"),
		},
		{
			name: "email already registered",
			cmd: &command.RegisterUserCommand{
				Email:    "test@example.com",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: func(ctx context.Context, user *domain.User) error {
				return postgres.ErrEmailAlreadyExists
			},
			expectedUser: nil,
			expectedErr:  ErrEmailAlreadyRegistered,
		},
		{
			name: "repo error",
			cmd: &command.RegisterUserCommand{
				Email:    "test@example.com",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: func(ctx context.Context, user *domain.User) error {
				return errors.New("repo error")
			},
			expectedUser: nil,
			expectedErr:  errors.New("repo error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockUserRepository{
				saveFunc: tt.mockSaveFunc,
			}

			uc := &AuthUsecase{repo: mockRepo}

			result, err := uc.RegisterUser(tt.cmd)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err.Error() != tt.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if result == nil {
					t.Fatal("expected user, got nil")
				}
				if result.Email.String() != tt.expectedUser.Email.String() {
					t.Errorf("expected email %v, got %v", tt.expectedUser.Email, result.Email)
				}
				if result.Role != tt.expectedUser.Role {
					t.Errorf("expected role %v, got %v", tt.expectedUser.Role, result.Role)
				}
			}
		})
	}
}

func TestAuthUsecase_Login(t *testing.T) {
	tests := []struct {
		name            string
		cmd             *command.LoginCommand
		mockGetUserFunc func(ctx context.Context, email, password string) (*domain.User, error)
		expectedUser    *domain.User
		expectedErr     error
	}{
		{
			name: "successful login",
			cmd: &command.LoginCommand{
				Email:    "test@example.com",
				Password: "testpass123",
			},
			mockGetUserFunc: func(ctx context.Context, email, password string) (*domain.User, error) {
				if email == "test@example.com" {
					emailObj, _ := common.NewEmail(email)
					passwordObj, _ := common.NewPassword("testpass123")
					hashedPassword, _ := passwordObj.Encrypt()
					return &domain.User{
						ID:       uuid.New(),
						Email:    emailObj,
						Password: hashedPassword,
						Role:     common.UserRole,
					}, nil
				}
				return nil, ErrUserNotFound
			},
			expectedUser: &domain.User{
				Email: common.Email("test@example.com"),
				Role:  common.UserRole,
			},
			expectedErr: nil,
		},
		{
			name: "user not found",
			cmd: &command.LoginCommand{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
			mockGetUserFunc: func(ctx context.Context, email, password string) (*domain.User, error) {
				return nil, ErrUserNotFound
			},
			expectedUser: nil,
			expectedErr:  ErrUserNotFound,
		},
		{
			name: "wrong password",
			cmd: &command.LoginCommand{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			mockGetUserFunc: func(ctx context.Context, email, password string) (*domain.User, error) {
				emailObj, _ := common.NewEmail(email)
				passwordObj, _ := common.NewPassword("testpass123")
				hashedPassword, _ := passwordObj.Encrypt()
				return &domain.User{
					ID:       uuid.New(),
					Email:    emailObj,
					Password: hashedPassword,
					Role:     common.UserRole,
				}, nil
			},
			expectedUser: nil,
			expectedErr:  ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockUserRepository{
				getUserFunc: tt.mockGetUserFunc,
			}

			uc := &AuthUsecase{repo: mockRepo}

			result, err := uc.Login(tt.cmd)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err.Error() != tt.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if result == nil {
					t.Fatal("expected user, got nil")
				}
				if result.Email.String() != tt.expectedUser.Email.String() {
					t.Errorf("expected email %v, got %v", tt.expectedUser.Email, result.Email)
				}
				if result.Role != tt.expectedUser.Role {
					t.Errorf("expected role %v, got %v", tt.expectedUser.Role, result.Role)
				}
			}
		})
	}
}

func TestAuthUsecase_RegisterDummyUser(t *testing.T) {
	tests := []struct {
		name         string
		cmd          *command.RegisterDummyUserCommand
		mockSaveFunc func(ctx context.Context, user *domain.User) error
		expectedUser *domain.User
		expectedErr  error
	}{
		{
			name: "successful dummy registration",
			cmd: &command.RegisterDummyUserCommand{
				ID:       uuid.New(),
				Email:    "dummy@example.com",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: func(ctx context.Context, user *domain.User) error {
				if user.Email.String() == "dummy@example.com" && user.Role == common.UserRole {
					return nil
				}
				return errors.New("unexpected")
			},
			expectedUser: &domain.User{
				Email: common.Email("dummy@example.com"),
				Role:  common.UserRole,
			},
			expectedErr: nil,
		},
		{
			name: "invalid email for dummy",
			cmd: &command.RegisterDummyUserCommand{
				ID:       uuid.New(),
				Email:    "invalid-email",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: nil,
			expectedUser: nil,
			expectedErr:  errors.New("mail: missing '@' or angle-addr"),
		},
		{
			name: "email already registered for dummy",
			cmd: &command.RegisterDummyUserCommand{
				ID:       uuid.New(),
				Email:    "dummy@example.com",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: func(ctx context.Context, user *domain.User) error {
				return postgres.ErrEmailAlreadyExists
			},
			expectedUser: nil,
			expectedErr:  ErrEmailAlreadyRegistered,
		},
		{
			name: "repo error for dummy",
			cmd: &command.RegisterDummyUserCommand{
				ID:       uuid.New(),
				Email:    "dummy@example.com",
				Password: "password123",
				Role:     "user",
			},
			mockSaveFunc: func(ctx context.Context, user *domain.User) error {
				return errors.New("repo error")
			},
			expectedUser: nil,
			expectedErr:  errors.New("repo error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockUserRepository{
				saveFunc: tt.mockSaveFunc,
			}

			uc := &AuthUsecase{repo: mockRepo}

			result, err := uc.RegisterDummyUser(tt.cmd)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err.Error() != tt.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if result == nil {
					t.Fatal("expected user, got nil")
				}
				if result.Email.String() != tt.expectedUser.Email.String() {
					t.Errorf("expected email %v, got %v", tt.expectedUser.Email, result.Email)
				}
				if result.Role != tt.expectedUser.Role {
					t.Errorf("expected role %v, got %v", tt.expectedUser.Role, result.Role)
				}
				if result.ID != tt.cmd.ID {
					t.Errorf("expected ID %v, got %v", tt.cmd.ID, result.ID)
				}
			}
		})
	}
}
