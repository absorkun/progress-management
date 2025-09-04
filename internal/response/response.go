package response

import "github.com/gofiber/fiber/v3"

type Res struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// 200
func OK(c fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(Res{true, "OK", data})
}

// 204
func NotFound(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusNotFound).JSON(Res{false, message, nil})
}

// 400
func BadRequest(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusBadRequest).JSON(Res{false, message, nil})
}

// 401
func Unauthorized(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(Res{false, message, nil})
}

// 500
func InternalServerError(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusInternalServerError).JSON(Res{false, message, nil})
}
