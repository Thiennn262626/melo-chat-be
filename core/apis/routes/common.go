package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterCommonRouter(router *gin.RouterGroup) {
	common := router.Group("/ping")
	{
		common.GET("/", func(ctx *gin.Context) {
			ctx.JSON(200, "success")
		})
	}
}
