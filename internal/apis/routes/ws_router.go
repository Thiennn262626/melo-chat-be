package routes

import (
	"melo-chat-be/internal/apis/middlewares"
	"melo-chat-be/internal/dependencies"

	"github.com/gin-gonic/gin"
)

func WebSocketRouter(router *gin.RouterGroup, container *dependencies.Container) {
	wsCtr := container.WSController
	router.Use(middlewares.WSAuthMiddleware())
	{
		router.GET("", wsCtr.Handle)
	}
}
