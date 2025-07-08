package repositories

import (
	"context"
	"fmt"
	"melo-chat-be/core/entities"
	mappers "melo-chat-be/core/mappings"
	"melo-chat-be/core/models"
	"melo-chat-be/core/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository struct {
	Collection *mongo.Collection
	Redis      *utils.R
}

func NewUserRepository(db *mongo.Database, redis *utils.R) *UserRepository {
	return &UserRepository{Collection: db.Collection("users"), Redis: redis}
}

func (r *UserRepository) GetMyProfileByID(ctx context.Context, userID string) (*entities.User, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("ID không hợp lệ: %v", err)
	}

	var user models.UserModel
	err = r.Collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return mappers.UserModelToEntity(&user), nil
}
