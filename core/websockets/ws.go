package websocket

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Chấp nhận mọi nguồn gốc, bạn có thể giới hạn ở đây
	},
}

func HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Println("❌ Upgrade thất bại:", err)
		return
	}
	defer conn.Close()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("🔌 Mất kết nối:", err)
			break
		}
		fmt.Printf("📩 Tin nhắn nhận: %s\n", string(msg))
		conn.WriteMessage(websocket.TextMessage, []byte("Đã nhận: "+string(msg)))
	}
}
