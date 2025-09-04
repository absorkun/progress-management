package endpoint

import (
	"github.com/absorkun/progress-management/config"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

type globalEndpoint struct {
	App fiber.Router
}

func NewGlobalEndpoint(app fiber.Router) *globalEndpoint {
	return &globalEndpoint{App: app}
}

func (en *globalEndpoint) Api() {
	en.App.Use(logger.New())
	en.App.Use(cors.New(config.CorsConfig()))
}
