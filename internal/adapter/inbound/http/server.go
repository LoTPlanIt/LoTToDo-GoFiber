package http

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/middleware"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type RouteRegistrar interface {
	RegisterRoutes(r fiber.Router)
}

// ErrorMapperProvider เป็น interface เสริม: module ไหนมี error ของตัวเองให้ implement
type ErrorMapperProvider interface {
	ErrorMapper() httpx.ErrorMapper
}

func NewApp(log *slog.Logger, registrars ...RouteRegistrar) *fiber.App {
	var mappers []httpx.ErrorMapper
	for _, r := range registrars {
		if p, ok := r.(ErrorMapperProvider); ok {
			mappers = append(mappers, p.ErrorMapper())
		}
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.NewErrorHandler(log, mappers...)})
	app.Use(logger.New(), recover.New())

	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")
	for _, r := range registrars {
		r.RegisterRoutes(api)
	}
	return app
}
