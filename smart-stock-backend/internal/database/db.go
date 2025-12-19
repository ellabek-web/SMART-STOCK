package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/eliasbek/smart-stock-backend/internal/models" // ← ADD THIS LINE
	"github.com/eliasbek/smart-stock-backend/internal/config"
)
var DB *gorm.DB

func ConnectDB() {
	config.LoadConfig()
	var err error
	DB, err = gorm.Open(postgres.Open(config.AppConfig.DBURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate models (create tables)
	DB.AutoMigrate(&models.User{})
	DB.AutoMigrate(&models.PasswordResetToken{})
	log.Println("Database connected and migrated")
}