package routes

import (
	"melo-chat-be/internal/dependencies"

	"github.com/gin-gonic/gin"
)

func RoomRouter(router *gin.RouterGroup, container *dependencies.Container) {
	roomCtr := container.RoomController
	room := router.Group("/rooms")
	{
		room.GET("/exist", roomCtr.CheckDMExistHandler)
		room.POST("/", roomCtr.CreateRoomHandler) // creat room
		room.GET("/", roomCtr.ListMyRoomsHandler)
		room.GET("/:id", roomCtr.RoomDetailHandler)
		room.GET("/search", roomCtr.SearchRoomsHandler)
		room.POST("/set-read/:id", roomCtr.SetReadRoomHandler)
		room.POST("/set-unread/:id", roomCtr.SetUnreadRoomHandler)
	}
}
