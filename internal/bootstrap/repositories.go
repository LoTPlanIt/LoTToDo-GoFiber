package bootstrap

import (
	"LoTToDo-GoFiber/internal/adapter/outbound/persistence/gorm/userrepo"
	"LoTToDo-GoFiber/internal/application/user/port"

	"gorm.io/gorm"
)

type Repositories struct {
	User port.UserRepository
	// Product port.ProductRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{
		User: userrepo.NewUserRepository(db),
		// Product: productrepo.NewProductRepository(db)
	}
}
