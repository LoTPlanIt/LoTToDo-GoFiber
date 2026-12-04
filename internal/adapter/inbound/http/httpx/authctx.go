package httpx

import "github.com/gofiber/fiber/v2"

type userIDKey struct{}

func SetUserID(c *fiber.Ctx, id uint) { c.Locals(userIDKey{}, id) }

// MustUserID คืน 401 ถ้าไม่มี user id (เช่น ลืมใส่ middleware ที่ route)
func MustUserID(c *fiber.Ctx) (uint, error) {
	id, ok := c.Locals(userIDKey{}).(uint)
	if !ok {
		return 0, NewAppError(fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	return id, nil
}
