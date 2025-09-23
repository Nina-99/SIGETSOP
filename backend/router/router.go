package router

import (
	"net/http"

	"github.com/Nina-99/SIGETSOP/backend/config"
	"github.com/Nina-99/SIGETSOP/backend/controller"
	"github.com/Nina-99/SIGETSOP/backend/middleware"
	"github.com/gin-gonic/gin"
)

func NewRouter(userController *controller.UserController, roleController *controller.RoleController) *gin.Engine {
	service := gin.Default()
	config.SetupCORS(service)
	// service.Static()
	service.GET("", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, "welcome home")
	})
	service.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(404, gin.H{"code": "PAGE_NOT_FOUND", "message": "Page not found"})
	})
	api := service.Group("/api")
	{
		api.POST("/register", userController.Register)
		api.POST("/login", userController.Login)
		api.POST("/rolecreate", roleController.Create)
		api.GET("/role/:username", userController.GetUserByUsername)
		usersRouter := api.Group("/users")
		usersRouter.Use(middleware.JWTAuthMiddleware())
		{
			usersRouter.GET("/", userController.FindAll)
			usersRouter.DELETE("/:id", userController.Delete)
			usersRouter.PUT("/:id", userController.Update)
		}
	}
	return service
}
