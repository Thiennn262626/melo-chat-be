package repositories

import (
	"context"
	"melo-chat-be/internal/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MessageRepository struct {
	BaseMongoRepo
}

func NewMessageRepository(db *mongo.Database) *MessageRepository {
	return &MessageRepository{BaseMongoRepo{db: db}}
}

func (r *MessageRepository) InsertMessage(ctx context.Context, msg *models.MessageModel) (*models.MessageModel, error) {
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now().UTC()
	}
	res, err := r.messages().InsertOne(ctx, msg)
	if err != nil {
		return nil, err
	}
	msg.ID = res.InsertedID.(primitive.ObjectID)
	return msg, nil
}

func (r *MessageRepository) LoadRecentMessagesBySeqDesc(ctx context.Context, roomID primitive.ObjectID, limit int) ([]models.MessageModel, error) {
	if limit <= 0 {
		limit = 50
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "seq", Value: -1}}).
		SetLimit(int64(limit))

	cur, err := r.messages().Find(ctx, bson.M{"roomId": roomID}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.MessageModel
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MessageRepository) ListByRoomBeforeSeqDesc(
	ctx context.Context,
	roomID primitive.ObjectID,
	beforeSeq int64,
	limit int,
) ([]models.MessageModel, error) {
	filter := bson.M{"roomId": roomID}
	if beforeSeq > 0 {
		filter["seq"] = bson.M{"$lt": beforeSeq}
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "seq", Value: -1}}).
		SetLimit(int64(limit))

	cur, err := r.messages().Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.MessageModel
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}
