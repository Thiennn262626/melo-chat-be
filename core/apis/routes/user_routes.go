package routes

import (
	"melo-chat-be/core/apis/controllers"
	"melo-chat-be/core/apis/middlewares"

	"github.com/gin-gonic/gin"
)

func UserRouter(router *gin.RouterGroup) {
	user := router.Group("/user")
	{
		user.GET("/my-info", controllers.InstanceUserController.GetMyProfile, middlewares.AuthMiddleware())
	}
}
