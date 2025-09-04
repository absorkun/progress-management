package handler

import (
	"errors"
	"time"

	"github.com/absorkun/progress-management/database/model"
	"github.com/absorkun/progress-management/internal/response"
	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type userResponse struct {
	ID        uint      `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
}

type usersHandler struct {
	DB *gorm.DB
}

func NewUserHandler(db *gorm.DB) *usersHandler {
	return &usersHandler{DB: db}
}

func (h *usersHandler) GetAll(c fiber.Ctx) error {
	var users []userResponse
	var fields = []string{"id", "name", "email", "created_at", "updated_at", "deleted_at"}

	var result = h.DB.
		Table("users").
		Select(fields).
		Find(&users)

	if result.Error != nil {
		return response.InternalServerError(c, result.Error.Error())
	}

	return response.OK(c, users)
}

func (h *usersHandler) GetById(c fiber.Ctx) error {
	var id = c.Params("id")
	var user userResponse
	var fields = []string{"id", "name", "email", "created_at", "updated_at", "deleted_at"}

	var result = h.DB.
		Table("users").
		Select(fields).
		First(&user, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return response.NotFound(c, "User with id "+id+" not found")
		}
		return response.InternalServerError(c, result.Error.Error())
	}

	return response.OK(c, user)
}

func (h *usersHandler) Add(c fiber.Ctx) error {
	type userCreateDto struct {
		Name     string `json:"name" validate:"required,max=100"`
		Email    string `json:"email" validate:"required,email,max=100"`
		Password string `json:"password" validate:"required,min=6,max=100"`
	}
	var body userCreateDto
	if err := c.Bind().Body(&body); err != nil {
		return response.BadRequest(c, err.Error())
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return response.InternalServerError(c, err.Error())
	}

	var user = model.User{
		Name:     body.Name,
		Email:    body.Email,
		Password: string(hashedPassword),
	}

	var result = h.DB.Create(&user)
	if result.Error != nil || result.RowsAffected == 0 {
		return response.InternalServerError(c, result.Error.Error())
	}

	return c.SendStatus(fiber.StatusCreated)
}

func (h *usersHandler) Update(c fiber.Ctx) error {
	var id = c.Params("id")

	type updateUserDto struct {
		Name     string `json:"name" validate:"omitempty,max=100"`
		Email    string `json:"email" validate:"omitempty,email,max=100"`
		Password string `json:"password" validate:"omitempty,min=6,max=100"`
	}
	var body updateUserDto
	if err := c.Bind().Body(&body); err != nil {
		return response.BadRequest(c, err.Error())
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return response.InternalServerError(c, err.Error())
	}

	var user = model.User{
		Name:     body.Name,
		Email:    body.Email,
		Password: string(hashedPassword),
	}

	var result = h.DB.Where("id = ?", id).Updates(&user)
	if result.Error != nil || result.RowsAffected == 0 {
		return response.InternalServerError(c, result.Error.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *usersHandler) Remove(c fiber.Ctx) error {
	var id = c.Params("id")
	var result = h.DB.Unscoped().Delete(&model.User{}, id)
	if result.Error != nil {
		return response.InternalServerError(c, result.Error.Error())
	}

	if result.RowsAffected == 0 {
		return response.NotFound(c, "Nothing happen. either user not found or something else")
	}

	return c.SendStatus(fiber.StatusNoContent)
}
