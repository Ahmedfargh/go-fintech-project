package config

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() {
	LoadEnv() // Load environment variables from .env file
	// DSN: Data Source Name
	user_name := GetEnv("DB_USER")
	password := GetEnv("DB_PASSWORD")
	host := GetEnv("DB_HOST")
	port := GetEnv("DB_PORT")
	db_name := GetEnv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user_name, password, host, port, db_name)

	// Open connection with advanced GORM config
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Logs SQL queries in console
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Access underlying sql.DB to set pool limits
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	DB = db
	fmt.Println("Database connection established!")
}
