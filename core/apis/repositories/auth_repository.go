package repositories

import (
	"context"
	"fmt"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthRepository struct {
	Collection *mongo.Collection
}

func NewAuthRepository(db *mongo.Database) *AuthRepository {
	return &AuthRepository{Collection: db.Collection("users")}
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
