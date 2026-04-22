package middlewares

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func NoMethodHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{"error": ""})
	}
}

func NoRouteHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": ""})
	}
}

func RecoveryHandler(ctx *gin.Context) {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("panic: %v\n", err)
			debug.PrintStack()
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": ""})
			ctx.Abort()
		}
	}()

	ctx.Next()
}
