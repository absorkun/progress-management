package endpoint

import (
	"github.com/absorkun/progress-management/config"
	"github.com/absorkun/progress-management/internal/handler"
	jwtware "github.com/absorkun/progress-management/internal/jwt"
	"github.com/gofiber/fiber/v3"
)

type healthEndpoint struct {
	App fiber.Router
}

func NewHealthEndpoint(app fiber.Router) *healthEndpoint {
	return &healthEndpoint{App: app}
}

func (en *healthEndpoint) Api() {
	var api = en.App.Group("/health")
	var healthHandler = handler.NewHealthHandler()
	api.Get("", healthHandler.Ping)

	api.Use(jwtware.New(config.JwtConfig()))
	api.Get("/jwt", healthHandler.PingJwt)
}
