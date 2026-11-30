package bootstrap

import (
	httpadapter "LoTToDo-GoFiber/internal/adapter/inbound/http"
	"LoTToDo-GoFiber/internal/adapter/inbound/http/userhttp"
	"LoTToDo-GoFiber/internal/adapter/outbound/persistence/gorm/gormx"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func NewApp(db *gorm.DB, log *slog.Logger) *fiber.App {
	txm := gormx.NewTxManager(db)
	repos := NewRepositories(db)
	svcs := NewServices(repos, txm)

	return httpadapter.NewApp(
		log,
		userhttp.NewUserHandler(svcs.User),
		// producthttp.NewProductHandler(svcs.Product),
	)
}
