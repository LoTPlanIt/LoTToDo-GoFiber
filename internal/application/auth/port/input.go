package port

import (
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"context"
	"time"
)

/* --------------------------------- Command -------------------------------- */
type RegisterCommand struct {
	Name     string
	Email    string
	Password string
}

type LoginCommand struct {
	Email    string
	Password string
}

/* --------------------------------- Result --------------------------------- */
type AccessToken struct {
	Token     string
	ExpiresAt time.Time
}

type AuthService interface {
	Register(ctx context.Context, cmd RegisterCommand) (*userdomain.User, error)
	Login(ctx context.Context, cmd LoginCommand) (*AccessToken, error)
}
