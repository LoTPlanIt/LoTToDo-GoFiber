package port

import (
	domain "LoTToDo-GoFiber/internal/domain/user"
	"context"
)

// UserRepository คือ outbound port ที่ adapter ฝั่ง DB implement
// ต้องคืน domain.ErrNotFound เมื่อไม่พบข้อมูล
type UserRepository interface {
	FindAll(ctx context.Context) ([]*domain.User, error)
	FindByID(ctx context.Context, id uint) (*domain.User, error)
}
