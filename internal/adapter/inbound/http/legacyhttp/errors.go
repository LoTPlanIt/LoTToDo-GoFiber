package legacyhttp

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	authdomain "LoTToDo-GoFiber/internal/domain/auth"
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

func ErrorMiddleware(log *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err == nil {
			return nil
		}

		if ve, ok := errors.AsType[*httpx.ValidationError](err); ok {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": ve.Fields})
		}

		switch {
		case errors.Is(err, authdomain.ErrInvalidCredentials):
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid username or password"})
		case errors.Is(err, userdomain.ErrEmailTaken):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "email already in use"})
		case errors.Is(err, userdomain.ErrUsernameTaken):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "username already in use"})
		}

		if fe, ok := errors.AsType[*fiber.Error](err); ok {
			return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
		}

		log.ErrorContext(c.UserContext(), "unhandled legacy error", "err", err, "path", c.Path())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
}
