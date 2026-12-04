package bootstrap

import (
	httpadapter "LoTToDo-GoFiber/internal/adapter/inbound/http"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/authhttp"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/middleware"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/userhttp"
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
		authhttp.NewAuthHandler(svcs.Auth),
		userhttp.NewUserHandler(svcs.User, authMW),
		// producthttp.NewProductHandler(svcs.Product),
	), nil
}
