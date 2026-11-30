package middleware

import "github.com/gofiber/fiber/v2"

// Auth เป็น placeholder: เปลี่ยนเป็น JWT validation จริงตามต้องการ
func Auth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Get("Authorization") == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing authorization header")
		}
		return c.Next()
	}
}
