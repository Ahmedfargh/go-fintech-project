package cmd

import (
	"fmt"

	config "go-tech/internals/Config"
	entities "go-tech/internals/Entities"
)

func Migrate() {
	config.ConnectDatabase()
	db := config.DB
	err := db.AutoMigrate(&entities.User{}, &entities.City{}, &entities.Country{})
	if err != nil {
		fmt.Println("Migration failed:", err)
		return
	}

	fmt.Println("Database migration completed successfully!")
}
