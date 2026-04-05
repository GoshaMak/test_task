package command

import (
	"fmt"

	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
)

type LoginCommand struct {
	Email    string
	Password string
}

func NewLoginCommand(req *dto.LoginRequest) (*LoginCommand, error) {
	if req.Email == "" {
		return nil, fmt.Errorf("empty email")
	}
	if req.Password == "" {
		return nil, fmt.Errorf("empty password")
	}
	return &LoginCommand{
		Email:    req.Email,
		Password: req.Password,
	}, nil
}
