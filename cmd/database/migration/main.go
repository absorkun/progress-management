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
	helper.LogError(db.AutoMigrate(&model.User{}))

	fmt.Println("Database migrated successfully")
}
