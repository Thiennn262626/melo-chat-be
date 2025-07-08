package repositories

import (
	"context"
	"fmt"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/models"
	"melo-chat-be/core/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthRepository struct {
	Collection *mongo.Collection
	Redis      *utils.R
}

func NewAuthRepository(db *mongo.Database, redis *utils.R) *AuthRepository {
	return &AuthRepository{Collection: db.Collection("users"), Redis: redis}
}

func (r *AuthRepository) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	var user entities.User
	err := r.Collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) FindAccountByEmail(ctx context.Context, email string) (*models.UserModel, error) {
	var user models.UserModel
	err := r.Collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) FindAccountByID(ctx context.Context, userID string) (*models.UserModel, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("ID không hợp lệ: %v", err)
	}

	var user models.UserModel
	err = r.Collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) Create(ctx context.Context, user *models.UserModel) error {
	user.CreatedAt = time.Now().UTC()
	user.Status = "offline"
	_, err := r.Collection.InsertOne(ctx, user)
	return err
}

type SessionInfo struct {
	JTI       string    `json:"jti"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Gọi khi login thành công
func (r *AuthRepository) SaveSession(ctx context.Context, userID, jti, userAgent, ip string, exp time.Time) error {
	session := SessionInfo{
		JTI:       jti,
		UserAgent: userAgent,
		IP:        ip,
		IssuedAt:  time.Now(),
		ExpiresAt: exp,
	}

	key := fmt.Sprintf("session:%s:%s", userID, jti)
	ttl := time.Until(exp)
	return r.Redis.SetJSON(ctx, key, session, ttl) // custom helper lưu JSON
}

func (r *AuthRepository) GetUserSessions(ctx context.Context, userID string) ([]SessionInfo, error) {
	pattern := fmt.Sprintf("session:%s:*", userID)
	keys, err := r.Redis.Keys(ctx, pattern)
	if err != nil {
		return nil, err
	}

	var sessions []SessionInfo
	for _, key := range keys {
		var s SessionInfo
		err := r.Redis.GetJSON(ctx, key, &s)
		if err == nil {
			sessions = append(sessions, s)
		}
	}
	return sessions, nil
}

func (r *AuthRepository) RevokeSession(ctx context.Context, userID, jti string) error {
	key := fmt.Sprintf("session:%s:%s", userID, jti)

	// Get session info để tính TTL còn lại
	var session SessionInfo
	if err := r.Redis.GetJSON(ctx, key, &session); err != nil {
		return err
	}
	ttl := time.Until(session.ExpiresAt)

	// Thêm vào blacklist
	blacklistKey := fmt.Sprintf("blacklist:%s", jti)
	if err := r.Redis.Set(ctx, blacklistKey, "revoked", ttl); err != nil {
		return err
	}

	// Xóa khỏi danh sách session
	return r.Redis.Del(ctx, key)
}
