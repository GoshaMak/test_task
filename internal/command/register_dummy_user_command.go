package command

import (
	"github.com/google/uuid"
)

type RegisterDummyUserCommand struct {
	ID       uuid.UUID
	Email    string
	Password string
	Role     string
}

func NewRegisterDummyUserCommand(
	id uuid.UUID,
	email,
	password,
	role string,
) (*RegisterDummyUserCommand, error) {
	return &RegisterDummyUserCommand{
		ID:       id,
		Email:    email,
		Password: password,
		Role:     role,
	}, nil
}
