package endpoint

import (
	"github.com/absorkun/progress-management/internal/handler"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type authEndpoint struct {
	App fiber.Router
}

func NewAuthEndpoint(app fiber.Router) *authEndpoint {
	return &authEndpoint{App: app}
}

func (en *authEndpoint) Api(db *gorm.DB) {
	var api = en.App.Group("/api/v1/auth")
	var authHandler = handler.NewAuthHandler(db)

	api.Post("login", authHandler.Login)
}
