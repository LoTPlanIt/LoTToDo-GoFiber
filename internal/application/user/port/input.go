package port

import (
	domain "LoTToDo-GoFiber/internal/domain/user"
	"context"
)

// RegisterCommand อยู่ใน package port เพื่อเลี่ยง import cycle
type RegisterCommand struct {
	Name     string
	Email    string
	Password string
}

// UserService คือ inbound port ที่ handler เรียกใช้
type UserService interface {
	Register(ctx context.Context, cmd RegisterCommand) (*domain.User, error)
	GetAll(ctx context.Context) ([]*domain.User, error)
	GetByID(ctx context.Context, id uint) (*domain.User, error)
}
