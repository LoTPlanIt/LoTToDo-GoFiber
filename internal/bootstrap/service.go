package bootstrap

import (
	appuser "LoTToDo-GoFiber/internal/application/user"
	"LoTToDo-GoFiber/internal/application/user/port"
)

type Services struct {
	User port.UserService
	// Product port.ProductService
}

func NewServices(r Repositories, txm port.TxManager) Services {
	return Services{
		User: appuser.NewService(r.User),
		// Product:appproduct.NewService(r.Product,txm)
	}
}
