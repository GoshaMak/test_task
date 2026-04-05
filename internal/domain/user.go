package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
)

type User struct {
	ID        uuid.UUID
	Email     common.Email
	Password  common.Password
	Role      common.Role
	CreatedAt time.Time
}

func NewUser(email, password, role string) (*User, error) {
	mail, err := common.NewEmail(email)
	if err != nil {
		return nil, err
	}
	pswd, err := common.NewPassword(password)
	if err != nil {
		return nil, err
	}
	hashed, err := pswd.Encrypt()
	if err != nil {
		return nil, err
	}
	role_, err := common.NewRole(role)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:        uuid.New(),
		Email:     mail,
		Password:  hashed,
		Role:      role_,
		CreatedAt: time.Now(),
	}, nil
}

func NewUserWithID(id uuid.UUID, email, password, role string) (*User, error) {
	mail, err := common.NewEmail(email)
	if err != nil {
		return nil, err
	}
	pswd, err := common.NewPassword(password)
	if err != nil {
		return nil, err
	}
	hashed, err := pswd.Encrypt()
	if err != nil {
		return nil, err
	}
	role_, err := common.NewRole(role)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:        id,
		Email:     mail,
		Password:  hashed,
		Role:      role_,
		CreatedAt: time.Now(),
	}, nil
}
