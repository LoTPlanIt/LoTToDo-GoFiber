package middleware

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

// ErrorHandler ใช้เป็น fiber.Config.ErrorHandler เพื่อให้ error เป็น JSON รูปแบบเดียวกัน
func NewErrorHandler(log *slog.Logger, mappers ...httpx.ErrorMapper) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		if ve, ok := errors.AsType[*httpx.ValidationError](err); ok {
			return httpx.Fail(c, fiber.StatusUnprocessableEntity,
				"VALIDATION_ERROR", "validation failed", ve.Fields)
		}
		if ae, ok := errors.AsType[*httpx.AppError](err); ok {
			return httpx.Fail(c, ae.Status, ae.Code, ae.Message, nil)
		}
		for _, m := range mappers {
			if ae, ok := m(err); ok {
				return httpx.Fail(c, ae.Status, ae.Code, ae.Message, nil)
			}
		}
		if fe, ok := errors.AsType[*fiber.Error](err); ok {
			return httpx.Fail(c, fe.Code, "HTTP_ERROR", fe.Message, nil)
		}

		log.ErrorContext(c.UserContext(), "unhandled error",
			"err", err, "method", c.Method(), "path", c.Path())
		return httpx.Fail(c, fiber.StatusInternalServerError,
			"INTERNAL", "internal server error", nil)
	}
}
