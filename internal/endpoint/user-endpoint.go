package endpoint

import (
	"github.com/absorkun/progress-management/internal/handler"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type userEndpoint struct {
	App fiber.Router
}

func NewUserEndpoint(app fiber.Router) *userEndpoint {
	return &userEndpoint{App: app}
}

func (en *userEndpoint) Api(db *gorm.DB) {
	var api = en.App.Group("/api/v1/users")
	var userHandler = handler.NewUserHandler(db)

	api.Get("", userHandler.GetAll)
	api.Get(":id", userHandler.GetById)
	api.Post("", userHandler.Add)
	api.Put(":id", userHandler.Update)
	api.Delete(":id", userHandler.Remove)

}
