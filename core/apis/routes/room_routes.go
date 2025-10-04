package routes

import (
	"melo-chat-be/core/dependencies"

	"github.com/gin-gonic/gin"
)

func RoomRouter(router *gin.RouterGroup, container *dependencies.Container) {
	roomCtr := container.RoomController
	room := router.Group("/rooms")
	{
		room.GET("/exist", roomCtr.CheckDMExistHandler)
		room.POST("/", roomCtr.CreateRoomHandler) // creat room
		room.GET("/", roomCtr.ListMyRoomsHandler)
		// room.GET("/:id/messages", roomCtr.ListMessagesHandler) //?before_seq=12345&limit=30
	}
}
