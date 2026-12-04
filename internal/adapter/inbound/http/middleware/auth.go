package middleware

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	authport "LoTToDo-GoFiber/internal/application/auth/port"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// Auth ตรวจ "Authorization: Bearer <token>" แล้วเก็บ user id ลง c.Locals
func Auth(v authport.TokenVerifier) fiber.Handler {
	return func(c *fiber.Ctx) error {
		scheme, token, ok := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
		token = strings.TrimSpace(token)
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			c.Set(fiber.HeaderWWWAuthenticate, "Bearer")
			return httpx.NewAppError(fiber.StatusUnauthorized, "UNAUTHORIZED", "missing or malformed authorization header")
		}

		id, err := v.Verify(token)
		if err != nil {
			c.Set(fiber.HeaderWWWAuthenticate, "Bearer")
			return httpx.NewAppError(fiber.StatusUnauthorized, "INVALID_TOKEN", "invalid or expired token")
		}

		httpx.SetUserID(c, id)
		return c.Next()
	}
}
