package services

import (
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type WSService struct {
	Repo  *repositories.ChatRepository
	Redis *utils.R
}

func NewWSService(repo *repositories.ChatRepository, redis *utils.R) *WSService {
	return &WSService{Repo: repo, Redis: redis}
}

func (s *WSService) SendToUser(toUserID, fromUserID, message string) {

}

func (s *WSService) SaveSession(ctx *gin.Context, sessionID, connID string, claims *jwt.RegisteredClaims) {
	// key := fmt.Sprintf("user:%s:session:%s", claims.Subject, sessionID)
	// data := map[string]string{
	// 	"conn_id": connID,
	// 	"status":  "online",
	// }
	// ttl := time.Until(claims.ExpiresAt.Time)
	// s.Repo.SaveSession(ctx, key, data, ttl)
}
