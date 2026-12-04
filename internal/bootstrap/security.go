package bootstrap

import (
	"LoTToDo-GoFiber/internal/adapter/outbound/security"
	authport "LoTToDo-GoFiber/internal/application/auth/port"
	"LoTToDo-GoFiber/internal/platform/config"

	"golang.org/x/crypto/bcrypt"
)

type Security struct {
	Hasher   authport.PasswordHasher
	Issuer   authport.TokenIssuer
	Verifier authport.TokenVerifier
}

func NewSecurity(cfg *config.Config) Security {
	jwt := security.NewJWT(cfg.JWTSecret, cfg.JWTTTL)
	return Security{
		Hasher:   security.NewBcryptHasher(bcrypt.DefaultCost),
		Issuer:   jwt,
		Verifier: jwt,
	}
}
