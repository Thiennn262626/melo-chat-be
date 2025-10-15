package middlewares

import (
	"errors"
	"fmt"
	"log"
	"melo-chat-be/core/dependencies"
	"melo-chat-be/core/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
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
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		log.Println("claims: ", claims)
		user_id := claims.Subject
		c.Set("user_id", user_id)

		// account_info, err := container.AuthController.Service.Repo.FindAccountByID(c, user_id)
		// if err != nil {
		// 	c.JSON(http.StatusUnauthorized, gin.H{"error": "Người dùng không tồn tại"})
		// 	c.Abort()
		// 	return
		// }
		// // Gán thông tin user vào context
		// c.Set("user_id", account_info.ID.Hex())
		// log.Println("AuthMiddleware - account_info.ID.Hex(): ", account_info.ID.Hex())

		c.Next()
	}
}

// ValidateToken giả lập kiểm tra token, bạn cần thay bằng logic thực tế
func ValidateToken(token string) (*jwt.RegisteredClaims, error) {
	claims, err := utils.JWT.DecodeAccessToken(token)
	if err != nil {
		return nil, err
	}
	initKey := fmt.Sprintf("ACCESS_TOKEN_%s", claims.ID) // kiểm tra bằng JTI
	// Kiểm tra blacklist (giả sử token đã bị thu hồi)
	blacklisted, err := IsTokenBlacklisted(initKey)
	if err != nil {
		return nil, fmt.Errorf("failed to check token blacklist: %w", err)
	}
	if blacklisted {
		return nil, errors.New("token has been revoked")
	}

	return claims, nil
}

// IsTokenBlacklisted kiểm tra token dựa trên JTI hoặc userID trong hệ thống blacklist
func IsTokenBlacklisted(keyCheck string) (bool, error) {
	log.Println(keyCheck)
	// TODO: Replace this with actual blacklist lookup from Redis, DB, etc.
	// Ví dụ: return redisClient.Exists("blacklist:" + jti), nil
	return false, nil // giả lập: token chưa bị blacklist
}
