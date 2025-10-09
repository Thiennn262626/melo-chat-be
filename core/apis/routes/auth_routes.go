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
		auth.GET("/check-email", authCtr.CheckEmailHandler)

		// session handler
		protected := auth.Group("/")
		protected.Use(middlewares.AuthMiddleware(container))
		{
			protected.POST("/logout", authCtr.LogoutHandler)
			protected.GET("/sessions", authCtr.ListSessionsHandler)
			protected.DELETE("/sessions/:jti", authCtr.LogoutSessionHandler)
		}
	}
}
