package userhttp

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/middleware"

	"github.com/gofiber/fiber/v2"
)

func (h *UserHandler) RegisterRoutes(r fiber.Router) {
	users := r.Group("/users")
	users.Post("/", h.Register)
	users.Get("/", h.GetAll)
	users.Get("/:id", middleware.Auth(), h.GetByID)
}
