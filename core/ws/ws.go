package ws

import (
	"encoding/json"
	"log"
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
	Service *WSService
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

	// Lặp đọc tin nhắn
	for {
		var msg models.WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			log.Println("read:", err)
			break
		}

		switch msg.Type {
		case "auth":
			var auth models.AuthPayload
			json.Unmarshal(msg.Data, &auth)
			claims, err := utils.JWT.DecodeAccessToken(auth.AccessToken)
			if err != nil {
				c.sendWSError(conn, "Unauthorized")
				conn.Close()
				return
			}
			userID := claims.Subject
			client.UserID = userID
			client.IsAuthenticated = true
			WsManager.Register(client)
			c.Service.SaveSession(ctx, client.SessionID, client.ConnID, claims)
			c.sendWSResponse(conn, "Authentication Successful!")

		case "chat":
			if !client.IsAuthenticated {
				c.sendWSError(conn, "Unauthorized: Please authenticate first")
				continue
			}
			var chat models.ChatPayload
			if err := json.Unmarshal(msg.Data, &chat); err != nil {
				c.sendWSError(conn, "Payload không hợp lệ")
				continue
			}
			log.Println("\nfromUserID:" + client.UserID + "\ntoUserID:" + chat.ToUserID + "\nmessage:" + chat.Message)
			conn := WsManager.GetConn(client.UserID)
			if conn == nil {
				log.Println("fromUserID, toUserID, message: ", chat.ToUserID, client.UserID, chat.Message)
				c.sendWSError(conn.Conn, "Unauthorized")
				return
			}

			c.Service.SendToUser(chat.ToUserID, client.UserID, chat.Message)

		default:
			c.sendWSError(conn, "Lệnh không hợp lệ")
		}
	}
}

func (c *WSController) sendWSError(conn *websocket.Conn, messageError string) {
	errData, _ := json.Marshal(models.ErrorMessage{Message: messageError})
	conn.WriteJSON(models.WSMessage{
		Type: "error",
		Data: errData,
	})
}

func (c *WSController) sendWSResponse(conn *websocket.Conn, message string) {
	messageData, _ := json.Marshal(models.ErrorMessage{Message: message})
	conn.WriteJSON(models.WSMessage{
		Type: "response",
		Data: messageData,
	})
}
