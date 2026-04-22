package middlewares

import (
	"melo-chat-be/internal/constants"
	"melo-chat-be/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// RefreshTokenMiddleware kiểm tra token từ header Cookie
func RefreshTokenMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Lấy token từ header Authorization
		cookieHeader, err := ctx.Cookie("refresh_token")
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
			return
		}
		// TODO: Kiểm tra token có hợp lệ không
		claims, err := ValidateRefreshToken(cookieHeader)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		// kiểm tra session tồn tại thay vì chỉ blacklist
		// key := fmt.Sprintf("session:%s:%s", claims.Subject, claims.ID)
		// exists, err := utils.RedisService.Exists(ctx, key) // tồn tại -> token vẫn hợp lệ
		// if err != nil || !exists {
		// 	return nil, errors.New("refresh token is revoked or expired")
		// }
		// Lưu thông tin người dùng vào context
		ctx.Set(constants.CtxUserID, claims.Subject)
		// Token hợp lệ, tiếp tục xử lý request
		ctx.Next()
	}
}

// ValidateToken giả lập kiểm tra token, bạn cần thay bằng logic thực tế
func ValidateRefreshToken(token string) (*jwt.RegisteredClaims, error) {
	claims, err := utils.JWT.DecodeRefreshToken(token)
	if err != nil {
		return nil, err
	}

	// initKey := fmt.Sprintf("blacklist:%s", claims.ID) // kiểm tra bằng JTI
	// // Kiểm tra blacklist (giả sử token đã bị thu hồi)
	// blacklisted, err := IsTokenBlacklisted(initKey)
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to check token blacklist: %w", err)
	// }
	// if blacklisted {
	// 	return nil, errors.New("token has been revoked")
	// }

	return claims, nil
}
