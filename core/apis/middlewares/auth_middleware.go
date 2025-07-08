package middlewares

import (
	"log"
	"melo-chat-be/core/dependencies"
	"melo-chat-be/core/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(container *dependencies.Container) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Lấy token từ header Authorization: Bearer <token>
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Thiếu Authorization header"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Sai định dạng token"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		claims, err := utils.JWT.DecodeAccessToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err})
			c.Abort()
			return
		}
		log.Println("claims: ", claims)
		user_id := claims.Subject

		log.Println("user_id: ", user_id)

		account_info, err := container.AuthController.Service.Repo.FindAccountByID(c, user_id)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Người dùng không tồn tại"})
			c.Abort()
			return
		}
		log.Println("account_info: ", account_info)
		// Gán thông tin user vào context
		c.Set("user_id", account_info.ID)

		c.Next()
	}
}
