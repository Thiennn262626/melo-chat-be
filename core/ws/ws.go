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
				ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				conn.Close()
				return
			}
			log.Println("claims: ", claims)
			userID := claims.Subject
			client.UserID = userID
			// WsManager.Register(client)
			c.Service.SaveSession(ctx, client.SessionID, client.ConnID, claims)

		case "chat":
			var chat models.ChatPayload

			json.Unmarshal(msg.Data, &chat)
			c.Service.SendToUser(chat.ToUserID, client.UserID, chat.Message)

		case "refresh_token":
			var refresh models.RefreshTokenPayload
			json.Unmarshal(msg.Data, &refresh)
			claims, err := utils.JWT.DecodeAccessToken(refresh.RefreshToken)
			if err != nil {
				ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				conn.Close()
				return
			}
			log.Println("claims: ", claims)
			newAccessToken, err := utils.JWT.GenerateAccessToken(claims.Subject)
			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				conn.Close()
				return
			}
			conn.WriteJSON(gin.H{"type": "new_access_token", "access_token": newAccessToken})

		default:
			conn.WriteJSON(gin.H{"type": "error", "message": "Lệnh không hợp lệ"})
		}
	}
}
