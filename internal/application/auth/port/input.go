package port

import (
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"context"
	"time"
)

/* --------------------------------- Command -------------------------------- */
type RegisterCommand struct {
	Username string
	Email    string
	Password string
}

type LoginCommand struct {
	Identifier string
	Password   string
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
