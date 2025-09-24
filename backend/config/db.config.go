package config

import (
	"fmt"
	"log"
	"os"

	"github.com/Nina-99/SIGETSOP/backend/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	connectionStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))
	db, err := gorm.Open(postgres.Open(connectionStr), &gorm.Config{})

	if err != nil {
		log.Fatal("Falied to Connected of DataBase", err)
	}

	fmt.Println("Connected Successfully to the DataBase")

	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatal("Falied to Migrate of Table User", err)
	}
	if err := db.AutoMigrate(&models.Role{}); err != nil {
		log.Fatal("Falied to Migrate of Table Role", err)
	}
	if err := db.AutoMigrate(&models.Ranks{}); err != nil {
		log.Fatal("Falied to Migrate of Table Ranks", err)
	}
	if err := db.AutoMigrate(&models.PolicePersonnel{}); err != nil {
		log.Fatal("Falied to Migrate of Table PolicePersonnel", err)
	}
	DB = db
}
