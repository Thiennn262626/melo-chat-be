package routes

import (
	"melo-chat-be/config"
	"melo-chat-be/core/apis/controllers"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/apis/services"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(router *gin.RouterGroup) {
	authRepo := repositories.NewAuthRepository(config.MongoDatabase)
	authService := &services.AuthService{Repo: authRepo}
	userCtr := &controllers.AuthController{Service: authService}

	auth := router.Group("/auth")
	{
		auth.POST("/register", userCtr.RegisterHandler)
		// auth.POST("/login", controllers.Login)
	}
}
