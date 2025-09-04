package main

import (
	"github.com/absorkun/progress-management/config"
	"github.com/absorkun/progress-management/database"
	"github.com/absorkun/progress-management/helper"
	"github.com/absorkun/progress-management/internal/endpoint"
	"github.com/gofiber/fiber/v3"
)

func main() {
	helper.InitDotEnv()

	var (
		app            = fiber.New(config.FiberConfig())
		host           = helper.DesireHost("0.0.0.0")
		port           = helper.DesirePort("3000")
		db             = database.New()
		userEndpoint   = endpoint.NewUserEndpoint(app)
		authEndpoint   = endpoint.NewAuthEndpoint(app)
		healthEndpoint = endpoint.NewHealthEndpoint(app)
		globalEndpoint = endpoint.NewGlobalEndpoint(app)
	)

	globalEndpoint.Api()
	healthEndpoint.Api()

	userEndpoint.Api(db)
	authEndpoint.Api(db)

	helper.LogError(app.Listen(host + ":" + port))
}
