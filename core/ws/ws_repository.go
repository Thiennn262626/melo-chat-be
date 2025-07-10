package ws

import (
	"context"
	"melo-chat-be/core/utils"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

// type Session struct {
// 	UserID string
// 	SID    string
// 	CID    string
// 	Conn   *websocket.Conn
// }

type WSRepository struct {
	Collection *mongo.Collection
	Redis      *utils.R
}

func NewWSRepository(db *mongo.Database, redis *utils.R) *WSRepository {
	return &WSRepository{Collection: db.Collection("users"), Redis: redis}
}
func (r *WSRepository) SaveMessageOffline(fromUserID, toUserID, message string) {

}
func (r *WSRepository) SaveSession(ctx context.Context, key string, data map[string]string, ttl time.Duration) {

}

// func sessionKey(userID, sid, cid string) string {
// 	return "ws:session:" + userID + ":" + sid + ":" + cid
// }

// func (ss *WSRepository) RegisterSession(s *Session) {
// 	key := sessionKey(s.UserID, s.SID, s.CID)

// 	ctx := context.Background()
// 	err := ss.Redis.Set(ctx, key, "active", 30*time.Minute)
// 	if err != nil {
// 		log.Println("Redis SET error:", err)
// 		return
// 	}

// 	log.Printf("[WS] Registered: user=%s sid=%s cid=%s", s.UserID, s.SID, s.CID)
// }

// func (ss *WSRepository) RemoveSession(s *Session) {
// 	key := sessionKey(s.UserID, s.SID, s.CID)
// 	ss.Redis.Del(context.Background(), key)
// 	log.Printf("[WS] Removed: user=%s sid=%s cid=%s", s.UserID, s.SID, s.CID)
// }
