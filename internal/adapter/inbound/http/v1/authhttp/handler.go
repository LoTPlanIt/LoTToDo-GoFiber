package authhttp

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	authport "LoTToDo-GoFiber/internal/application/auth/port"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct{ svc authport.AuthService }

func NewAuthHandler(svc authport.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) ErrorMapper() httpx.ErrorMapper { return MapError }

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	req, err := httpx.BindAndValidate[RegisterRequest](c)
	if err != nil {
		return err
	}
	u, err := h.svc.Register(c.UserContext(), req.toCommand())
	if err != nil {
		return err
	}
	return httpx.Created(c, toRegisterResponse(u))
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	req, err := httpx.BindAndValidate[LoginRequest](c)
	if err != nil {
		return err
	}
	tok, err := h.svc.Login(c.UserContext(), req.toCommand())
	if err != nil {
		return err
	}
	return httpx.OK(c, toLoginResponse(tok))
}
