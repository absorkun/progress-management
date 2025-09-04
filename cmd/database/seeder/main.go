package main

import (
	"fmt"

	"github.com/absorkun/progress-management/database"
	"github.com/absorkun/progress-management/database/model"
	"github.com/absorkun/progress-management/helper"
)

func main() {
	helper.InitDotEnv()

	var db = database.New()

	var hashedPassword, err = helper.EnHashPasword("password")
	helper.LogError(err)

	var admin = model.User{
		Name:     "Admin",
		Email:    "admin@gmail.com",
		Password: string(hashedPassword),
	}

	var user = model.User{
		Name:     "User",
		Email:    "user@gmail.com",
		Password: string(hashedPassword),
	}

	helper.LogError(db.Where(&model.User{Email: admin.Email}).FirstOrCreate(&admin).Error)
	helper.LogError(db.Where(&model.User{Email: user.Email}).FirstOrCreate(&user).Error)

	fmt.Println("Database seeded successfully")
}
