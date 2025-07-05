package routes

import (
	"melo-chat-be/core/dependencies"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(router *gin.RouterGroup, container *dependencies.Container) {
	authCtr := container.AuthController

	auth := router.Group("/auth")
	{
		auth.POST("/register", authCtr.RegisterHandler)
		auth.POST("/login", authCtr.LoginHandler)
	}
}
