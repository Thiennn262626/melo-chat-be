package routes

import (
	"melo-chat-be/core/apis/middlewares"
	"melo-chat-be/core/dependencies"

	"github.com/gin-gonic/gin"
)

func UserRouter(router *gin.RouterGroup, container *dependencies.Container) {
	userCtr := container.UserController
	user := router.Group("/user")
	{
		user.GET("/my-info", middlewares.AuthMiddleware(container), userCtr.GetMyProfileHandler)
	}
}
