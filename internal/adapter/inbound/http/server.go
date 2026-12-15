package http

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/middleware"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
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

type Group struct {
	Prefix     string
	Middleware []fiber.Handler
	Registrars []RouteRegistrar
}

func NewApp(log *slog.Logger, allowedOrigins []string, groups ...Group) *fiber.App {
	var mappers []httpx.ErrorMapper
	for _, g := range groups {
		for _, r := range g.Registrars {
			if p, ok := r.(ErrorMapperProvider); ok {
				mappers = append(mappers, p.ErrorMapper())
			}
		}
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.NewErrorHandler(log, mappers...)})
	if len(allowedOrigins) > 0 {
		app.Use(cors.New((cors.Config{
			AllowOrigins:     strings.Join(allowedOrigins, ","),
			AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
			AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
			AllowCredentials: false,
			MaxAge:           600,
		})))
	}
	app.Use(logger.New(), recover.New())

	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	for _, g := range groups {
		api := app.Group(g.Prefix, g.Middleware...)
		for _, r := range g.Registrars {
			r.RegisterRoutes(api)
		}
	}
	return app
}
