package repositories

import (
	"context"
	"fmt"
	"melo-chat-be/internal/helpers"
	"melo-chat-be/internal/models"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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

func (r *UserRepository) SearchUsersByKeyword(
	ctx context.Context, me primitive.ObjectID, q string, skip, limit int,
) ([]models.UserModel, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	filter := bson.M{
		"_id": bson.M{"$ne": me}, // loại trừ bản thân
	}
	if s := strings.TrimSpace(q); s != "" {
		// norm := strings.ToLower(s)
		qenorm := helpers.EmailNorm(q)
		qnorm := helpers.UsernameNorm(s) // "thien nguyen" từ "Thiện Nguyễn"
		// match theo prefix username/email; có thể dùng regex ^norm nếu muốn fuzzy hơn
		filter["$or"] = []bson.M{
			{"username_norm": bson.M{"$regex": "^" + regexp.QuoteMeta(qnorm)}},
			// {"email_norm": bson.M{"$regex": "^" + regexp.QuoteMeta(qenorm)}}, // tìm gần giống (like)
			{"email_norm": qenorm}, // tìm giống 100% (==)
		}
	}
	opts := options.Find().
		SetProjection(bson.M{ // không trả các trường nhạy cảm
			"passwordHash": 0,
		}).
		SetSort(bson.D{{Key: "username_norm", Value: 1}}).
		SetSkip(int64(skip)).
		SetLimit(int64(limit))

	cur, err := r.users().Find(ctx, filter, opts)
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
