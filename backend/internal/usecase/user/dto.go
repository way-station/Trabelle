package user

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/way-station/Trabelle/internal/domain/user"
)

type UserDto struct {
	ID        uuid.UUID
	Email     string
	Name      string
	CreatedAt time.Time
}

func NewUserDto(user *domain.User) *UserDto {
	return &UserDto{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
	}
}
