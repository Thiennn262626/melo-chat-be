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
		"https://melo-app.vercel.app",
		// thêm domain thật nếu có, ví dụ:
		// "https://app.yourdomain.com",
	}

	return func(c *gin.Context) {

		// log.Println(c.Request.Method, " CORS: ", c.Request.URL.RequestURI())
		origin := c.GetHeader("Origin")
		reqMethod := c.Request.Method
		reqHdrs := c.GetHeader("Access-Control-Request-Headers") // ví dụ: "authorization"

		// check whitelist
		allowOrigin := ""
		for _, o := range allowed {
			if strings.EqualFold(o, origin) {
				allowOrigin = o
				break
			}
		}

		// luôn set header trước khi trả lời (nếu Origin hợp lệ)
		if origin != "" && allowOrigin != "" {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", allowOrigin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Credentials", "true")
			if reqHdrs != "" {
				// echo y hệt browser yêu cầu (tránh sai khác chữ hoa/thường)
				h.Set("Access-Control-Allow-Headers", reqHdrs)
			} else {
				h.Set("Access-Control-Allow-Headers",
					"Origin, Content-Type, Accept, Authorization, X-Requested-With, Cache-Control, X-CSRF-Token, Accept-Encoding, Content-Length")
			}
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			// h.Set("Access-Control-Expose-Headers", "Content-Length") // nếu cần
		}

		// Preflight: trả sớm
		if reqMethod == http.MethodOptions {
			// Nếu có Origin nhưng KHÔNG nằm trong whitelist -> 403 rõ ràng
			if origin != "" && allowOrigin == "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			// Hợp lệ -> 204 (đã set header ở trên)
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		// Request thật: nếu có Origin nhưng không hợp lệ -> chặn luôn cho dễ debug
		if origin != "" && allowOrigin == "" {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}
