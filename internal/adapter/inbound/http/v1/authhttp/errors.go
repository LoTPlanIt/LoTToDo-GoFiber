package authhttp

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	authdomain "LoTToDo-GoFiber/internal/domain/auth"
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func MapError(err error) (*httpx.AppError, bool) {
	switch {
	case errors.Is(err, authdomain.ErrInvalidCredentials):
		return httpx.NewAppError(fiber.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid username, email or password"), true
	case errors.Is(err, authdomain.ErrInvalidToken):
		return httpx.NewAppError(fiber.StatusUnauthorized, "INVALID_TOKEN", "invalid or expired token"), true
	case errors.Is(err, userdomain.ErrInvalidUsername):
		return httpx.NewAppError(fiber.StatusUnprocessableEntity, "INVALID_USERNAME",
			"username must be 3-30 characters: a-z, 0-9, _ or ."), true
	case errors.Is(err, userdomain.ErrEmailTaken):
		return httpx.NewAppError(fiber.StatusConflict, "EMAIL_TAKEN", "email already in use"), true
	case errors.Is(err, userdomain.ErrUsernameTaken):
		return httpx.NewAppError(fiber.StatusConflict, "USERNAME_TAKEN", "username already in use"), true
	}
	return nil, false
}
