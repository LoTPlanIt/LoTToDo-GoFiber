package authhttp

import (
	authport "LoTToDo-GoFiber/internal/application/auth/port"
	"strings"
)

type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=30"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,maxbytes=72"`
}

func (r *RegisterRequest) Normalize() {
	r.Username = strings.ToLower(strings.TrimSpace(r.Username))
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

func (r RegisterRequest) toCommand() authport.RegisterCommand {
	return authport.RegisterCommand{Username: r.Username, Email: r.Email, Password: r.Password}
}

type LoginRequest struct {
	Identifier string `json:"identifier" validate:"required,max=254"`
	Password   string `json:"password" validate:"required,maxbytes=72"`
}

func (r *LoginRequest) Normalize() {
	r.Identifier = strings.ToLower(strings.TrimSpace(r.Identifier))
}

func (r LoginRequest) toCommand() authport.LoginCommand {
	return authport.LoginCommand{Identifier: r.Identifier, Password: r.Password}
}
