package routes

import (
	websocket "melo-chat-be/core/websocket"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// group /api
	api := router.Group("/api")
	{
		// ping
		RegisterCommonRouter(api)
		// authentication
		AuthRoutes(api)
		// user
		UserRouter(api)
	}

	// websocket
	router.GET("/ws", websocket.HandleWebSocket)
}
