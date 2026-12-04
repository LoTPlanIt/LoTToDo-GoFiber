package bootstrap

import (
	appauth "LoTToDo-GoFiber/internal/application/auth"
	authport "LoTToDo-GoFiber/internal/application/auth/port"
	appuser "LoTToDo-GoFiber/internal/application/user"
	userport "LoTToDo-GoFiber/internal/application/user/port"
	"fmt"
)

type Services struct {
	User   userport.UserService
	Auth   authport.AuthService
	Tokens authport.TokenVerifier // ให้ middleware/auth.go ใช้
	// Product port.ProductService
}

func NewServices(r Repositories, sec Security, txm userport.TxManager) (Services, error) {
	authSvc, err := appauth.NewService(r.AuthUsers, sec.Hasher, sec.Issuer)
	if err != nil {
		return Services{}, fmt.Errorf("auth service: %w", err)
	}
	return Services{
		User:   appuser.NewService(r.User),
		Auth:   authSvc,
		Tokens: sec.Verifier,
		// Product:appproduct.NewService(r.Product,txm)
	}, nil
}
