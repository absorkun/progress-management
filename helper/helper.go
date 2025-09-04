package helper

import (
	"log"
	"os"
	"time"

	"github.com/absorkun/progress-management/database/model"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func EncodeJwt(user model.User) (string, error) {
	var secretKey = os.Getenv("SECRET_KEY")
	if secretKey == "" {
		secretKey = "thisisverysecret"
	}

	var claims = jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"exp":   time.Now().Add(time.Minute).Unix(),
	}

	var token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	t, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return t, nil
}

func DecodeJwt(c fiber.Ctx) jwt.MapClaims {
	var user = c.Locals("user").(*jwt.Token)
	var claims = user.Claims.(jwt.MapClaims)
	return claims
}

func EnHashPasword(password string) (string, error) {
	var hashedPassword, err = bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func DeHashPassword(hashedPassword string, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return err
	}

	return nil
}

func InitDotEnv() {
	LogError(godotenv.Load())
}

func DesireHost(host string) string {
	var h = os.Getenv("HOST")
	if h == "" {
		return "0.0.0.0"
	}
	return host
}

func DesirePort(port string) string {
	var p = os.Getenv("PORT")
	if p == "" {
		return "80"
	}
	return port
}

func LogError(err error) {
	if err != nil {
		log.Fatal(err.Error())
	}
}
