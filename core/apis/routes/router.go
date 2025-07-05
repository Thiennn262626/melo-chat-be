package routes

import (
	"melo-chat-be/core/dependencies"
	websocket "melo-chat-be/core/websocket"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, container *dependencies.Container) {
	// group /api
	api := router.Group("/api")
	{
		// ping
		RegisterCommonRouter(api)
		// authentication
		AuthRoutes(api, container)
		// user
		UserRouter(api, container)
	}

	// websocket
	router.GET("/ws", websocket.HandleWebSocket)
}
