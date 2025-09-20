// middlewares/cors.go
package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	// Cho phép các origin dev của bạn
	allowed := []string{
		"http://localhost:3000",
		"http://127.0.0.1:3000",
		// thêm domain thật nếu có, ví dụ:
		// "https://app.yourdomain.com",
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowOrigin := ""

		for _, o := range allowed {
			if strings.EqualFold(o, origin) {
				allowOrigin = o
				break
			}
		}

		// Nếu khớp whitelist thì set chính xác Origin
		if allowOrigin != "" {
			c.Header("Access-Control-Allow-Origin", allowOrigin)
			c.Header("Vary", "Origin") // quan trọng khi dùng cache
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers",
				"Origin, Content-Type, Accept, Authorization, X-Requested-With, Cache-Control, X-CSRF-Token, Accept-Encoding, Content-Length")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			// (tuỳ chọn) nếu muốn đọc custom headers từ client:
			// c.Header("Access-Control-Expose-Headers", "Authorization, Set-Cookie")
		}

		// Trả preflight
		if c.Request.Method == http.MethodOptions {
			// Nếu không khớp whitelist, từ chối sớm để dev dễ thấy lỗi
			if allowOrigin == "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent) // 204
			return
		}

		// Nếu request thật mà không khớp whitelist → chặn
		if allowOrigin == "" && origin != "" {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()
	}
}
