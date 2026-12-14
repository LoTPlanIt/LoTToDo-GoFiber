package userhttp

import (
	"LoTToDo-GoFiber/internal/adapter/inbound/http/httpx"
	"LoTToDo-GoFiber/internal/application/user/port"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	svc  port.UserService
	auth fiber.Handler
}

func (h *UserHandler) ErrorMapper() httpx.ErrorMapper { return MapError }

func NewUserHandler(svc port.UserService, auth fiber.Handler) *UserHandler {
	return &UserHandler{svc: svc, auth: auth}
}

func (h *UserHandler) GetAll(c *fiber.Ctx) error {
	us, err := h.svc.GetAll(c.UserContext())
	if err != nil {
		return err
	}
	return httpx.OK(c, toUserResponses(us))
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	u, err := h.svc.GetByID(c.UserContext(), uint(id))
	if err != nil {
		return err
	}
	return httpx.OK(c, toUserResponse(u))
}
