package ws

import (
	"encoding/json"
	"log"
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/utils"
	"melo-chat-be/core/ws/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Chấp nhận mọi nguồn gốc, bạn có thể giới hạn ở đây
	},
}

type WSController struct {
	Service *services.WSService
}

func NewWSController(service *services.WSService) *WSController {
	return &WSController{Service: service}
}

func (c *WSController) WebSocketHandler(ctx *gin.Context) {
	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	client := &Connection{
		Conn:      conn,
		SessionID: uuid.NewString(),
		ConnID:    uuid.NewString(),
	}

	defer func() {
		WsManager.Unregister(client) // Đảm bảo xóa khi vòng lặp kết thúc
	}()

	// Lặp đọc tin nhắn
	for {
		var msg models.WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			log.Println("read:", err)
			break
		}

		switch msg.Type {
		case "auth":
			// trường hợp 1: thêm 1 connect hoàn toàn mới
			var auth models.AuthPayload
			json.Unmarshal(msg.Payload, &auth)
			claims, err := utils.JWT.DecodeAccessToken(auth.AccessToken)
			if err != nil {
				utils.SenderInstance.SendWSError(conn, "Unauthorized")
				conn.Close()
				return
			}
			userID := claims.Subject
			client.UserID = userID
			client.IsAuthenticated = true
			client.AccessTokenExp = claims.ExpiresAt.Time
			WsManager.Register(client)
			c.Service.SaveSession(ctx, client.SessionID, client.ConnID, claims)
			utils.SenderInstance.SendWSResponse(conn, "auth_ok", "Authentication Successful!")
			// trường hợp 2 là cập nhật token mới cho 1 connect cũ để giữ kết nối đó -> cập nhật lại clientsSorted

		case "chat":
			if !client.IsAuthenticated {
				utils.SenderInstance.SendWSError(conn, "Unauthorized: Please authenticate first")
				continue
			}
			var chat models.ChatPayload
			if err := json.Unmarshal(msg.Payload, &chat); err != nil {
				utils.SenderInstance.SendWSError(conn, "Payload không hợp lệ")
				continue
			}
			log.Println("\nfromUserID:" + client.UserID + "\ntoUserID:" + chat.ToUserID + "\nmessage:" + chat.Message)
			// conn := WsManager.GetConn(client.UserID)
			// if conn == nil {
			// 	log.Println("fromUserID, toUserID, message: ", chat.ToUserID, client.UserID, chat.Message)
			// 	//nếu không có connect
			// 	utils.SenderInstance.SendWSError(client.Conn, "Unauthorized")
			// 	return
			// }

			c.Service.SendToUser(chat.ToUserID, client.UserID, chat.Message)
		case "refresh":
			var auth models.AuthPayload
			json.Unmarshal(msg.Payload, &auth)
			claims, err := utils.JWT.DecodeAccessToken(auth.AccessToken)
			if err != nil {
				utils.SenderInstance.SendWSError(conn, "Token mới không hợp lệ")
				continue
			}
			client.AccessTokenExp = claims.ExpiresAt.Time
			// WsManager.UpdateSorted(client) // Cập nhật vị trí mới trong sorted list
			utils.SenderInstance.SendWSResponse(conn, "refresh_ok", "Token updated")
		default:
			utils.SenderInstance.SendWSError(conn, "Lệnh không hợp lệ")
		}
	}
}
