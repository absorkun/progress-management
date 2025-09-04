package handler

import (
	"time"

	"github.com/absorkun/progress-management/helper"
	"github.com/absorkun/progress-management/internal/response"
	"github.com/gofiber/fiber/v3"
)

type healthHandler struct {
}

func NewHealthHandler() *healthHandler {
	return &healthHandler{}
}

func (h *healthHandler) Ping(c fiber.Ctx) error {
	return response.OK(c, "pong!")
}

func (h *healthHandler) PingJwt(c fiber.Ctx) error {
	var claims = helper.DecodeJwt(c)
	var data = map[string]any{
		"sub":   claims["sub"].(string),
		"email": claims["email"].(string),
		"exp":   time.Unix(int64(claims["exp"].(float64)), 0),
	}
	return c.Status(fiber.StatusOK).JSON(data)
}
