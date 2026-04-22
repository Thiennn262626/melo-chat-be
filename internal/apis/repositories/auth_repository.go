package repositories

import (
	"context"
	"fmt"
	"log"
	"melo-chat-be/internal/models"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthRepository struct {
	BaseMongoRepo
}

func NewAuthRepository(db *mongo.Database) *AuthRepository {
	return &AuthRepository{BaseMongoRepo{db: db}}
}

func (r *AuthRepository) FindByEmail(ctx context.Context, email string) (*models.UserModel, error) {
	var user models.UserModel
	err := r.users().FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) FindAccountByEmail(ctx context.Context, email string) (*models.UserModel, error) {
	var user models.UserModel
	err := r.users().FindOne(ctx, bson.M{"email": email}).Decode(&user)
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
	err = r.users().FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		log.Println("err: ", err)
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) Create(ctx context.Context, user *models.UserModel) error {
	user.CreatedAt = time.Now().UTC()
	user.Status = "offline"
	_, err := r.users().InsertOne(ctx, user)
	return err
}

// Tạo unique index 1 lần lúc boot:
// db.users.createIndex({ email_norm: 1 }, { unique: true })
func (r *AuthRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	norm := strings.ToLower(strings.TrimSpace(email))
	err := r.users().FindOne(ctx, bson.M{"email": norm}).Err()
	if err == mongo.ErrNoDocuments {
		return false, nil
	}
	return err == nil, err
}
