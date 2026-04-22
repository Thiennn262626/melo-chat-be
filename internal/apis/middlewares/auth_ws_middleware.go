package middlewares

import (
	"melo-chat-be/internal/constants"
	"melo-chat-be/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func WSAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Lấy token từ header Authorization: Bearer <token>
		tokenString := c.DefaultQuery("access_token", "")
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not found access_token"})
			c.Abort()
			return
		}

		claims, err := utils.JWT.DecodeAccessToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		c.Set(constants.CtxUserID, claims.Subject)
		c.Set(constants.CtxAccessTokenExpires, claims.ExpiresAt.Format(constants.LayoutDateTime))

		c.Next()
	}
}
