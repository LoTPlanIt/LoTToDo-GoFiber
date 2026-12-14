package userhttp

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func MapError(err error) (*httpx.AppError, bool) {
	switch {
	case errors.Is(err, userdomain.ErrNotFound):
		return httpx.NewAppError(fiber.StatusNotFound, "USER_NOT_FOUND", "user not found"), true
	case errors.Is(err, userdomain.ErrEmailTaken):
		return httpx.NewAppError(fiber.StatusConflict, "EMAIL_TAKEN", "email already in use"), true
	}
	return nil, false
}
