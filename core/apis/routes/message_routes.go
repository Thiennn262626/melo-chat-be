package routes

import (
	"melo-chat-be/core/dependencies"

	"github.com/gin-gonic/gin"
)

func MessageRouter(router *gin.RouterGroup, container *dependencies.Container) {
	MessageCtr := container.MessageController
	Message := router.Group("/message")
	{
		Message.POST("/", MessageCtr.SendMessageHandler) // send message
	}
}
