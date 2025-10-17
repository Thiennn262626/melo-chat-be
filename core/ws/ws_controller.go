package ws

import (
	"log"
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
				// cho phép FE dev
				if origin == "http://localhost:3000" || origin == "http://127.0.0.1:3000" {
					return true
				}
				// cho phép same-origin (nếu có)
				if origin == "" {
					return true // Postman/không có Origin
				}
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
	meID := c.GetString("user_id")

	if meID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: user_id not found in context"})
		return
	}
	client := NewClient(ctl.hub, meID, conn, ctl.cfg)
	ctl.hub.register <- client

	// chạy pumps
	go client.writePump()
	client.readPump(c)
}
