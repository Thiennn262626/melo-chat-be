package repositories

import (
	"context"
	"errors"
	"melo-chat-be/core/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ChatRepository struct {
	db *mongo.Database
}

func NewChatRepository(db *mongo.Database) *ChatRepository {
	return &ChatRepository{db: db}
}

const (
	collRooms       = "rooms"
	collMemberships = "memberships"
	collMessages    = "messages"
	collUsers       = "users"
)

func (r *ChatRepository) rooms() *mongo.Collection       { return r.db.Collection(collRooms) }
func (r *ChatRepository) memberships() *mongo.Collection { return r.db.Collection(collMemberships) }
func (r *ChatRepository) messages() *mongo.Collection    { return r.db.Collection(collMessages) }
func (r *ChatRepository) users() *mongo.Collection       { return r.db.Collection(collUsers) }

func (r *ChatRepository) FindRoomByID(ctx context.Context, roomID primitive.ObjectID) (*models.RoomModel, error) {
	var out models.RoomModel
	err := r.rooms().FindOne(ctx, bson.M{"_id": roomID}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *ChatRepository) FindDMRoomByKey(ctx context.Context, dmKey string) (*models.RoomModel, error) {
	var out models.RoomModel
	err := r.rooms().FindOne(ctx, bson.M{"type": models.RoomDM, "dmKey": dmKey}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *ChatRepository) CreateRoom(ctx context.Context, room *models.RoomModel) (*models.RoomModel, error) {
	if room.CreatedAt.IsZero() {
		room.CreatedAt = time.Now().UTC()
	}
	if room.UpdatedAt.IsZero() {
		room.UpdatedAt = room.CreatedAt
	}
	res, err := r.rooms().InsertOne(ctx, room)
	if err != nil {
		return nil, err
	}
	room.ID = res.InsertedID.(primitive.ObjectID)
	return room, nil
}

// Tăng seq (atomic) và trả về seq mới
func (r *ChatRepository) IncRoomSeq(ctx context.Context, roomID primitive.ObjectID) (int64, error) {
	after := options.After
	opts := options.FindOneAndUpdate().SetReturnDocument(after)
	var updated struct {
		Seq int64 `bson:"seq"`
	}
	err := r.rooms().FindOneAndUpdate(
		ctx,
		bson.M{"_id": roomID},
		bson.M{"$inc": bson.M{"seq": 1}},
		opts,
	).Decode(&updated)
	if err != nil {
		return 0, err
	}
	return updated.Seq, nil
}

func (r *ChatRepository) UpdateRoomLastMessage(ctx context.Context, roomID primitive.ObjectID, lm *models.LastMessageModel, updatedAt time.Time) error {
	update := bson.M{
		"$set": bson.M{
			"lastMessage": lm,
			"updatedAt":   updatedAt,
		},
	}
	_, err := r.rooms().UpdateByID(ctx, roomID, update)
	return err
}
func (r *ChatRepository) ListMemberIDs(ctx context.Context, roomID primitive.ObjectID) ([]primitive.ObjectID, error) {
	cur, err := r.memberships().Find(ctx, bson.M{"roomId": roomID}, options.Find().SetProjection(bson.M{"userId": 1}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var ids []primitive.ObjectID
	for cur.Next(ctx) {
		var doc struct {
			UserID primitive.ObjectID `bson:"userId"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		ids = append(ids, doc.UserID)
	}
	return ids, cur.Err()
}

// Tăng unread cho tất cả member trừ exceptUserID
func (r *ChatRepository) IncUnreadExcept(ctx context.Context, roomID primitive.ObjectID, exceptUserID primitive.ObjectID, inc int64) error {
	filter := bson.M{"roomId": roomID}
	if !exceptUserID.IsZero() {
		filter["userId"] = bson.M{"$ne": exceptUserID}
	}
	_, err := r.memberships().UpdateMany(ctx, filter, bson.M{"$inc": bson.M{"unread": inc}})
	return err
}

// Đánh dấu đã đọc: set lastReadSeq/lastReadAt, reset unread = 0
func (r *ChatRepository) ResetUnreadAndSetLastRead(ctx context.Context, roomID, userID primitive.ObjectID, lastReadSeq int64, ts time.Time) error {
	if userID.IsZero() {
		return errors.New("userID required")
	}
	update := bson.M{
		"$set": bson.M{
			"lastReadSeq": lastReadSeq,
			"lastReadAt":  ts,
			"unread":      0,
		},
	}
	_, err := r.memberships().UpdateOne(ctx, bson.M{"roomId": roomID, "userId": userID}, update)
	return err
}

func (r *ChatRepository) InsertMessage(ctx context.Context, msg *models.MessageModel) (*models.MessageModel, error) {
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

func (r *ChatRepository) LoadRecentMessagesBySeqDesc(ctx context.Context, roomID primitive.ObjectID, limit int) ([]models.MessageModel, error) {
	if limit <= 0 {
		limit = 50
	}
	opts := options.Find().
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "seq", Value: -1}})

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
func (r *ChatRepository) FindUsersByIDs(ctx context.Context, ids []primitive.ObjectID) ([]models.UserModel, error) {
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

func (r *ChatRepository) EnsureIndexes(ctx context.Context) error {
	// rooms
	_, err := r.rooms().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "type", Value: 1}, {Key: "dmKey", Value: 1}}, Options: options.Index().SetUnique(true)}, // unique cho DM
		{Keys: bson.D{{Key: "updatedAt", Value: -1}}},
		{Keys: bson.D{{Key: "participants", Value: 1}}},
	})
	if err != nil {
		return err
	}

	// memberships
	_, err = r.memberships().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "userId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userId", Value: 1}}},
		{Keys: bson.D{{Key: "roomId", Value: 1}}},
	})
	if err != nil {
		return err
	}

	// messages
	_, err = r.messages().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "seq", Value: -1}}},       // phân trang theo seq
		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "createdAt", Value: -1}}}, // tuỳ
	})
	if err != nil {
		return err
	}

	// users
	_, err = r.users().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "username", Value: 1}}},
	})
	return err
}

func (r *ChatRepository) GetUnread(ctx context.Context, roomID, userID primitive.ObjectID) int64 {
	var doc struct {
		Unread int64 `bson:"unread"`
	}
	_ = r.memberships().FindOne(ctx, bson.M{"roomId": roomID, "userId": userID},
		options.FindOne().SetProjection(bson.M{"unread": 1})).Decode(&doc)
	return doc.Unread
}
