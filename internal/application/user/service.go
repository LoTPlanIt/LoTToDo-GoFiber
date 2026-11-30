package user

import (
	"LoTToDo-GoFiber/internal/application/user/port"
	domain "LoTToDo-GoFiber/internal/domain/user"
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type service struct {
	repo port.UserRepository
}

// NewService คืน interface (inbound port)
func NewService(repo port.UserRepository) port.UserService {
	return &service{repo: repo}
}

/* ----------------------------- Business Logic ----------------------------- */
func (s *service) Register(ctx context.Context, cmd port.RegisterCommand) (*domain.User, error) {
	_, err := s.repo.FindByEmail(ctx, cmd.Email)
	switch {
	case err == nil:
		return nil, domain.ErrEmailTaken
	case !errors.Is(err, domain.ErrNotFound):
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(cmd.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u, err := domain.New(cmd.Name, cmd.Email, string(hashed))
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) GetAll(ctx context.Context) ([]*domain.User, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) GetByID(ctx context.Context, id uint) (*domain.User, error) {
	return s.repo.FindByID(ctx, id)
}
