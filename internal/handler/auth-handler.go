package handler

import (
	"errors"

	"github.com/absorkun/progress-management/database/model"
	"github.com/absorkun/progress-management/helper"
	"github.com/absorkun/progress-management/internal/response"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type authHandler struct {
	DB *gorm.DB
}

func NewAuthHandler(db *gorm.DB) *authHandler {
	return &authHandler{DB: db}
}

func (h *authHandler) Login(c fiber.Ctx) error {
	type loginDto struct {
		Email    string `json:"email" form:"email" validate:"email,max=100,required"`
		Password string `json:"password" form:"password" validate:"min=6,max=100,required"`
	}
	var body loginDto
	if err := c.Bind().Body(&body); err != nil {
		return response.BadRequest(c, err.Error())
	}

	var user model.User
	var result = h.DB.First(&user, "email = ?", body.Email)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return response.NotFound(c, "User with email "+body.Email+" not found")
		}
		return response.InternalServerError(c, result.Error.Error())
	}

	if err := helper.DeHashPassword(user.Password, body.Password); err != nil {
		return response.Unauthorized(c, err.Error())
	}

	token, err := helper.EncodeJwt(user)
	if err != nil {
		return response.InternalServerError(c, err.Error())
	}
	return response.OK(c, fiber.Map{"access_token": token})
}
