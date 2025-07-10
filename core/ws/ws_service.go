package ws

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type WSService struct {
	Repo *WSRepository
}

func (s *WSService) SendToUser(toUserID, fromUserID, message string) {
	conn := WsManager.GetConn(toUserID)
	if conn == nil {
		log.Println("fromUserID, toUserID, message: ", fromUserID, toUserID, message)
		// Lưu tin nhắn vào MongoDB chờ client online
		s.Repo.SaveMessageOffline(fromUserID, toUserID, message)
		return
	}

	conn.Conn.WriteJSON(gin.H{
		"type":    "chat",
		"from":    fromUserID,
		"message": message,
	})
}

func (s *WSService) SaveSession(ctx *gin.Context, sessionID, connID string, claims *jwt.RegisteredClaims) {
	key := fmt.Sprintf("user:%s:session:%s", claims.Subject, sessionID)
	data := map[string]string{
		"conn_id": connID,
		"status":  "online",
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	s.Repo.SaveSession(ctx, key, data, ttl)
}
