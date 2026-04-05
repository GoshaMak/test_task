package common

import (
	"fmt"
)

// must be created via NewRole
type Role int

const (
	UserRole Role = iota
	AdminRole
)

const (
	user  = "user"
	admin = "admin"
)

func NewRole(v string) (Role, error) {
	switch v {
	case user:
		return UserRole, nil
	case admin:
		return AdminRole, nil
	default:
		return -1, fmt.Errorf("unknown role")
	}
}

func (r Role) String() string {
	return [2]string{user, admin}[r]
}
