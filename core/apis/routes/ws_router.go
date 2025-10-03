package routes

import (
	"melo-chat-be/core/dependencies"

	"github.com/gin-gonic/gin"
)

func WebSocketRouter(router *gin.RouterGroup, container *dependencies.Container) {
	wsCtr := container.WSController

	{
		router.GET("/", wsCtr.Handle)
	}
}
