package main

import (
	"log"
	"os"

	"github.com/Nina-99/SIGETSOP/backend/config"
	"github.com/Nina-99/SIGETSOP/backend/controller"
	"github.com/Nina-99/SIGETSOP/backend/repository"
	"github.com/Nina-99/SIGETSOP/backend/router"
	"github.com/Nina-99/SIGETSOP/backend/service"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("🚀 Could not load environment variables", err)
	}

	// NOTE: DataBase
	validate := validator.New()
	config.ConnectDB()

	//Init Repository
	userRepository := repository.NewUserRepositoryImpl(config.DB)
	roleRepository := repository.NewRoleRepositoryImpl(config.DB)

	//Init Service
	userService := service.NewUserServiceImpl(userRepository, validate)
	roleService := service.NewRoleServiceImpl(roleRepository, validate)

	//Init controller
	userController := controller.NewUserController(userService)
	roleController := controller.NewRoleController(roleService)

	//Init Router
	routes := router.NewRouter(userController, roleController)

	// NOTE: Use port of the .env or 8080 for default
	// Usar el puerto del .env o 8080 por defecto
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// NOTE: Here the server is located
	// Aqui se levanta el servidor
	routes.Run(":" + port)
}
