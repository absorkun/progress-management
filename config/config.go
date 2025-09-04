package config

import (
	"os"

	jwtware "github.com/absorkun/progress-management/internal/jwt"
	"github.com/goccy/go-json"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

type structValidator struct {
	validate *validator.Validate
}

func (v *structValidator) Validate(out any) error {
	return v.validate.Struct(out)
}

func FiberConfig() fiber.Config {
	return fiber.Config{
		StructValidator: &structValidator{validate: validator.New()},
		JSONEncoder:     json.Marshal,
		JSONDecoder:     json.Unmarshal,
	}
}

func CorsConfig() cors.Config {
	return cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders: []string{"*"},
	}
}

func JwtConfig() jwtware.Config {
	var secretKey = os.Getenv("SECRET_KEY")
	if secretKey == "" {
		secretKey = "thisisverysecret"
	}

	return jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(secretKey)},
	}
}
