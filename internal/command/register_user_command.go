package command

import (
	"fmt"

	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
)

type RegisterUserCommand struct {
	Email    string
	Password string
	Role     string
}

func NewRegisterCommand(req *dto.RegisterUserRequest) (*RegisterUserCommand, error) {
	if req.Email == "" {
		return nil, fmt.Errorf("empty email")
	}
	if req.Password == "" {
		return nil, fmt.Errorf("empty password")
	}
	if req.Role == "" {
		return nil, fmt.Errorf("empty role")
	}
	return &RegisterUserCommand{
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	}, nil
}
