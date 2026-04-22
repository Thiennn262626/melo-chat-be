package routes

import (
	"melo-chat-be/internal/dependencies"

	"github.com/gin-gonic/gin"
)

func MessageRouter(router *gin.RouterGroup, container *dependencies.Container) {
	MessageCtr := container.MessageController
	Message := router.Group("/message")
	{
		Message.POST("/", MessageCtr.SendMessageHandler)          // send message
		Message.GET("/:id", MessageCtr.GetMessageByRoomIdHandler) // get message/?room_id=...&limit=30&before_seq=1234
	}
}
