package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/common"
)

type UserDTO struct {
	ID        uuid.UUID    `json:"id"`
	Email     common.Email `json:"email"`
	Role      common.Role  `json:"role"`
	CreatedAt time.Time    `json:"created_at"`
}
