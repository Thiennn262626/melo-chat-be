package routes

import (
	"melo-chat-be/core/apis/middlewares"
	"melo-chat-be/core/dependencies"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(router *gin.RouterGroup, container *dependencies.Container) {
	authCtr := container.AuthController

	auth := router.Group("/auth")
	{
		auth.POST("/register", authCtr.RegisterHandler)
		auth.POST("/login", authCtr.LoginHandler)
		auth.POST("/refresh-token", middlewares.RefreshTokenMiddleware(), authCtr.ReFreshTokenHandler)

		// session handler
		auth.POST("/logout", middlewares.RefreshTokenMiddleware(), authCtr.LogoutHandler)
		auth.GET("/sessions", middlewares.RefreshTokenMiddleware(), authCtr.ListSessionsHandler)
		auth.DELETE("/sessions/:jti", middlewares.RefreshTokenMiddleware(), authCtr.LogoutSessionHandler)
	}
}
