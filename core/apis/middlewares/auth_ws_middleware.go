package middlewares

import (
	"log"
	"melo-chat-be/core/dependencies"
	"melo-chat-be/core/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func WSAuthMiddleware(container *dependencies.Container) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Lấy token từ header Authorization: Bearer <token>
		tokenString := c.DefaultQuery("access_token", "")
		log.Println("WSAuthMiddleware - access_token: ", tokenString)
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "not found access_token"})
			c.Abort()
			return
		}

		claims, err := utils.JWT.DecodeAccessToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		user_id := claims.Subject
		c.Set("user_id", user_id)

		c.Next()
	}
}
