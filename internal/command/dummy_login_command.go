package command

import (
	"fmt"

	"github.com/internships-backend/test-backend-GoshaMak/internal/dto"
)

type DummyLoginCommand struct {
	Role string
}

func NewDummyLoginCommand(
	req *dto.DummyLoginRequest,
) (*DummyLoginCommand, error) {
	r := req.Role
	if r != "user" && r != "admin" {
		return nil, fmt.Errorf("incorrect role")
	}
	return &DummyLoginCommand{
		Role: r,
	}, nil
}
