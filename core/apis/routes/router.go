package routes

import (
	"melo-chat-be/core/apis/middlewares"
	"melo-chat-be/core/dependencies"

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

		protected := api.Group("/")
		protected.Use(middlewares.AuthMiddleware(container))
		{
			// user
			UserRouter(protected, container)
			RoomRouter(protected, container)
			MessageRouter(protected, container)
		}
	}
	// router *gin.Engine
	// websocket
	ws := router.Group("/ws")
	container.WSController.Run()
	// ws.Use(middlewares.AuthMiddleware(container))
	{
		WebSocketRouter(ws, container)
	}
}
