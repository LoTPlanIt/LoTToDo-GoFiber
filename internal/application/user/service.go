package user

import (
	"LoTToDo-GoFiber/internal/application/user/port"
	domain "LoTToDo-GoFiber/internal/domain/user"
	"context"
)

type service struct {
	repo port.UserRepository
}

// NewService คืน interface (inbound port)
func NewService(repo port.UserRepository) port.UserService {
	return &service{repo: repo}
}

/* ----------------------------- Business Logic ----------------------------- */

func (s *service) GetAll(ctx context.Context) ([]*domain.User, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) GetByID(ctx context.Context, id uint) (*domain.User, error) {
	return s.repo.FindByID(ctx, id)
}
