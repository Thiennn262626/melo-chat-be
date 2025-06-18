package routes

import (
	websocket "melo-chat-be/core/websockets"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	AuthRoutes(router)
	api := router.Group("/api")
	{
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "pong"})
		})
	}

	router.GET("/ws", websocket.HandleWebSocket)
}
