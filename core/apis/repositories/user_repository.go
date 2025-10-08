package repositories

import (
	"context"
	"fmt"
	"melo-chat-be/core/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository struct {
	BaseMongoRepo
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{BaseMongoRepo{db: db}}
}

func (r *UserRepository) GetMyProfileByID(ctx context.Context, userID string) (*models.UserModel, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("ID không hợp lệ: %v", err)
	}

	var user models.UserModel
	err = r.users().FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindUsersByIDs(ctx context.Context, ids []primitive.ObjectID) ([]models.UserModel, error) {
	if len(ids) == 0 {
		return []models.UserModel{}, nil
	}
	cur, err := r.users().Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.UserModel
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}
func (r *UserRepository) FindMembershipOfUser(
	ctx context.Context,
	roomID, userID primitive.ObjectID,
) (*models.MembershipModel, error) {
	var m models.MembershipModel
	err := r.memberships().FindOne(ctx, bson.M{
		"roomId": roomID,
		"userId": userID,
	}).Decode(&m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
