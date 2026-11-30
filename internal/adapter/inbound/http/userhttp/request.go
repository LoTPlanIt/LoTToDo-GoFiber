package userhttp

import (
	"LoTToDo-GoFiber/internal/application/user/port"
	"strings"
)

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

func (r *RegisterRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

func (r RegisterRequest) toInput() port.RegisterCommand {
	return port.RegisterCommand{
		Name:     r.Name,
		Email:    r.Email,
		Password: r.Password,
	}
}
