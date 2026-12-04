package userhttp

import (
	"github.com/gofiber/fiber/v2"
)

func (h *UserHandler) RegisterRoutes(r fiber.Router) {
	users := r.Group("/users")
	users.Get("/", h.GetAll)
	// users.Get("/:id", h.auth, h.GetByID)
	users.Get("/:id", h.GetByID)
}
