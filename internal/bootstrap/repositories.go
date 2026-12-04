package bootstrap

import (
	"LoTToDo-GoFiber/internal/adapter/outbound/persistence/gorm/userrepo"
	authport "LoTToDo-GoFiber/internal/application/auth/port"
	userport "LoTToDo-GoFiber/internal/application/user/port"

	"gorm.io/gorm"
)

type Repositories struct {
	User      userport.UserRepository
	AuthUsers authport.UserStore
	// Product port.ProductRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{
		User:      userrepo.NewUserRepository(db),
		AuthUsers: userrepo.NewUserRepository(db),
		// Product: productrepo.NewProductRepository(db)
	}
}
