package routes

import (
	"melo-chat-be/core/dependencies"

	"github.com/gin-gonic/gin"
)

func WebSocketRouter(router *gin.RouterGroup, container *dependencies.Container) {
	userCtr := container.WSController

	{
		router.GET("/", userCtr.WebSocketHandler)
	}
}
