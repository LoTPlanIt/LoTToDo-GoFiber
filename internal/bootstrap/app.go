package bootstrap

import (
	httpadapter "LoTToDo-GoFiber/internal/adapter/inbound/http"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/legacyhttp"
	authLegacy "LoTToDo-GoFiber/internal/adapter/inbound/http/legacyhttp/authhttp"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/middleware"
	authv1 "LoTToDo-GoFiber/internal/adapter/inbound/http/v1/authhttp"
	userv1 "LoTToDo-GoFiber/internal/adapter/inbound/http/v1/userhttp"
	"LoTToDo-GoFiber/internal/adapter/outbound/persistence/gorm/gormx"
	"LoTToDo-GoFiber/internal/platform/config"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func NewApp(cfg *config.Config, db *gorm.DB, log *slog.Logger) (*fiber.App, error) {
	txm := gormx.NewTxManager(db)
	repos := NewRepositories(db)
	sec := NewSecurity(cfg)

	svcs, err := NewServices(repos, sec, txm)
	if err != nil {
		return nil, err
	}

	authMW := middleware.Auth(svcs.Tokens)
	return httpadapter.NewApp(
		log,
		cfg.CORSAllowedOrigins,
		httpadapter.Group{
			Prefix: "/api/v1",
			Registrars: []httpadapter.RouteRegistrar{
				authv1.NewAuthHandler(svcs.Auth),
				userv1.NewUserHandler(svcs.User, authMW),
				// producthttp.NewProductHandler(svcs.Product),
			},
		},
		httpadapter.Group{
			Prefix:     "/api/legacy",
			Middleware: []fiber.Handler{legacyhttp.ErrorMiddleware(log)},
			Registrars: []httpadapter.RouteRegistrar{
				authLegacy.NewAuthHandler(svcs.Auth),
			},
		},
	), nil
}
