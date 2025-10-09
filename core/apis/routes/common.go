package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterCommonRouter(router *gin.RouterGroup) {
	common := router.Group("/healthz")
	{
		common.GET("/", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{"ok": true})
		})
		common.HEAD("/api/healthz", func(ctx *gin.Context) {
			ctx.Status(204)
		})
	}
}
