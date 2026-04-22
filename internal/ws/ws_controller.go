package ws

import (
	"log"
	"melo-chat-be/internal/constants"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WSController struct {
	cfg      Config
	upgrader websocket.Upgrader
	hub      *Hub
}

func NewWSController(hub *Hub) *WSController {
	cfg := DefaultConfig()
	return &WSController{
		cfg: cfg,
		upgrader: websocket.Upgrader{
			ReadBufferSize:    4096,
			WriteBufferSize:   4096,
			EnableCompression: true,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")

				// 1. Danh sách các Origin được phép
				allowedOrigins := map[string]bool{
					// Môi trường Phát triển (FE Dev)
					"http://localhost:3000": true,
					"http://127.0.0.1:3000": true,
					// Môi trường Sản xuất/Thử nghiệm (Production/Staging)
					"https://melo-app.vercel.app": true, // <--- THÊM ORIGIN NÀY VÀO
				}

				// 2. Kiểm tra nếu Origin có trong danh sách cho phép
				if allowedOrigins[origin] {
					return true
				}

				// 3. Cho phép same-origin/không có Origin (ví dụ: Postman)
				if origin == "" {
					// Cần xem xét kỹ: Trong môi trường production,
					// bạn có thể KHÔNG muốn cho phép origin rỗng trừ khi bạn chắc chắn về luồng yêu cầu.
					return true
				}

				// Mọi Origin khác đều bị từ chối
				return false
			},
		},
		hub: hub,
	}
}

func (ctl *WSController) Run() {
	go ctl.hub.Run()
}

// Handle: GET /ws
func (ctl *WSController) Handle(c *gin.Context) {
	conn, err := ctl.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WS upgrade error: %v (Origin=%s)", err, c.Request.Header.Get("Origin"))
		return
	}
	_ = conn.SetReadDeadline(time.Now().Add(ctl.cfg.PongWait))

	meID := c.GetString(constants.CtxUserID)
	if meID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: user_id not found in context"})
		return
	}

	accessTokenExpiresAt := c.GetString(constants.CtxAccessTokenExpires)
	loc := time.Local
	// Month đã được validate regex YYYY-MM; parse an toàn:
	t, err := time.ParseInLocation(constants.LayoutDateTime, accessTokenExpiresAt, loc)

	client := NewClient(ctl.hub, meID, conn, ctl.cfg, t)
	ctl.hub.register <- client

	// chạy pumps
	go client.writePump()
	client.readPump(c)
}
