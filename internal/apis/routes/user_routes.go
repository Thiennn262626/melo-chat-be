package routes

import (
	"melo-chat-be/internal/dependencies"

	"github.com/gin-gonic/gin"
)

func UserRouter(router *gin.RouterGroup, container *dependencies.Container) {
	userCtr := container.UserController
	user := router.Group("/user")
	{
		user.GET("/check-auth", userCtr.CheckAuthHandler)
		user.GET("/my-info", userCtr.GetMyProfileHandler)
		user.GET("/search", userCtr.SearchUsersHandler)
	}
}
