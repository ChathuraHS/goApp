package api

import (
	"log"
	"unistay/config"
	"unistay/internal/api/rest"
	"unistay/internal/api/rest/handlers"
	"unistay/internal/domain"
	"unistay/internal/helper"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func StartServer(config config.AppConfig) { // If function starts with a capital letter, it is exported else it is private

	app := fiber.New() // := defines a new variable and assigns it a value

	db, err := gorm.Open(postgres.Open(config.Dsn), &gorm.Config{})

	if err != nil {
		log.Fatalf("failed to connect database")
	}

	log.Println("Database connected")

	//run migrations which will create tables based on the models
	db.AutoMigrate(&domain.User{})

	auth := helper.SetupAuth(config.AppSecret)

	rh := &rest.RestHandler{
		App:  app,
		DB:   db,
		Auth: auth,
	}

	setupRoutes(rh)

	app.Listen(config.ServerPort)
}

func setupRoutes(rh *rest.RestHandler) {
	//user handler
	handlers.SetupUserRoutes(rh)
	//transactions
	//catelog
}
