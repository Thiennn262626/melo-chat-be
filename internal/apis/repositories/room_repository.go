package repositories

import (
	"context"
	"errors"
	"melo-chat-be/internal/helpers"
	"melo-chat-be/internal/models"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type RoomRepository struct {
	BaseMongoRepo
}

func NewRoomRepository(db *mongo.Database) *RoomRepository {
	return &RoomRepository{BaseMongoRepo{db: db}}
}

func (r *RoomRepository) FindRoomByID(ctx context.Context, roomID primitive.ObjectID) (*models.RoomModel, error) {
	var out models.RoomModel
	err := r.rooms().FindOne(ctx, bson.M{"_id": roomID}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *RoomRepository) FindDMRoomByKey(ctx context.Context, dmKey string) (*models.RoomModel, error) {
	var out models.RoomModel
	err := r.rooms().FindOne(ctx, bson.M{"type": models.RoomDM, "dmKey": dmKey}).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *RoomRepository) CreateRoom(ctx context.Context, room *models.RoomModel) (*models.RoomModel, error) {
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

func (r *RoomRepository) InitMemberships(ctx context.Context, roomID primitive.ObjectID, pids []primitive.ObjectID) (int, error) {
	now := helpers.Now()

	// length = 0, capacity = len(pids)
	members := make([]interface{}, 0, len(pids))
	for _, id := range pids {
		members = append(members, &models.MembershipModel{
			RoomID:      roomID,
			UserID:      id,
			LastReadSeq: 0,
			LastReadAt:  now,
			Unread:      0,
			JoinedAt:    now,
		})
	}

	opts := options.InsertMany().SetOrdered(false) // không dừng ở doc lỗi (nếu có)
	res, err := r.memberships().InsertMany(ctx, members, opts)
	if err != nil {
		// nếu bạn đã set unique index (roomId,userId) unique,
		// có thể gặp duplicate key nếu gọi lại lần 2. Tùy ý: bỏ qua duplicate.
		// if we want to ignore dup:
		// if we detect writeException with code 11000, vẫn có thể tính số inserted IDs.
		var we mongo.WriteException
		if errors.As(err, &we) {
			// đếm tạm số insert thành công
			return len(res.InsertedIDs), nil
		}
		return 0, err
	}
	return len(res.InsertedIDs), nil
}

// Tăng seq (atomic) và trả về seq mới
func (r *RoomRepository) IncRoomSeq(ctx context.Context, roomID primitive.ObjectID) (int64, error) {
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

func (r *RoomRepository) UpdateRoomLastMessage(ctx context.Context, roomID primitive.ObjectID, lm *models.LastMessageModel, updatedAt time.Time) error {
	update := bson.M{
		"$set": bson.M{
			"lastMessage": lm,
			"updatedAt":   updatedAt,
		},
	}
	_, err := r.rooms().UpdateByID(ctx, roomID, update)
	return err
}
func (r *RoomRepository) ListMemberIDs(ctx context.Context, roomID primitive.ObjectID) ([]primitive.ObjectID, error) {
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
func (r *RoomRepository) IncUnreadExcept(ctx context.Context, roomID primitive.ObjectID, exceptUserID primitive.ObjectID, inc int64) error {
	filter := bson.M{"roomId": roomID}
	if !exceptUserID.IsZero() {
		filter["userId"] = bson.M{"$ne": exceptUserID}
	}
	_, err := r.memberships().UpdateMany(ctx, filter, bson.M{"$inc": bson.M{"unread": inc}})
	return err
}

// Đánh dấu đã đọc: set lastReadSeq/lastReadAt, reset unread = 0
func (r *RoomRepository) ResetUnreadAndSetLastRead(ctx context.Context, roomID, userID primitive.ObjectID, lastReadSeq int64, ts time.Time) error {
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

// Đánh dấu đã đọc/chưa đọc: set unread = 0 / 1
func (r *RoomRepository) SetReadOrUnread(ctx context.Context, roomID, userID primitive.ObjectID, isUnread bool) (int64, error) {
	if userID.IsZero() {
		return 0, errors.New("userID required")
	}
	unread := 0
	if isUnread {
		unread = 1
	}
	update := bson.M{
		"$set": bson.M{
			"unread": unread,
		},
	}
	_, err := r.memberships().UpdateOne(ctx, bson.M{"roomId": roomID, "userId": userID}, update)
	return int64(unread), err
}

func (r *RoomRepository) IsMember(ctx context.Context, roomID, userID primitive.ObjectID) (bool, error) {
	err := r.memberships().FindOne(ctx, bson.M{
		"roomId": roomID,
		"userId": userID,
	}).Err()
	if err == mongo.ErrNoDocuments {
		return false, nil
	}
	return err == nil, err
}

// func (r *RoomRepository) EnsureIndexes(ctx context.Context) error {
// 	// rooms
// 	_, err := r.rooms().Indexes().CreateMany(ctx, []mongo.IndexModel{
// 		{Keys: bson.D{{Key: "type", Value: 1}, {Key: "dmKey", Value: 1}}, Options: options.Index().SetUnique(true)}, // unique cho DM
// 		{Keys: bson.D{{Key: "updatedAt", Value: -1}}},
// 		{Keys: bson.D{{Key: "participants", Value: 1}}},
// 	})
// 	if err != nil {
// 		return err
// 	}

// 	// memberships
// 	_, err = r.memberships().Indexes().CreateMany(ctx, []mongo.IndexModel{
// 		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "userId", Value: 1}}, Options: options.Index().SetUnique(true)},
// 		{Keys: bson.D{{Key: "userId", Value: 1}}},
// 		{Keys: bson.D{{Key: "roomId", Value: 1}}},
// 	})
// 	if err != nil {
// 		return err
// 	}

// 	// messages
// 	_, err = r.messages().Indexes().CreateMany(ctx, []mongo.IndexModel{
// 		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "seq", Value: -1}}},       // phân trang theo seq
// 		{Keys: bson.D{{Key: "roomId", Value: 1}, {Key: "createdAt", Value: -1}}}, // tuỳ
// 	})
// 	if err != nil {
// 		return err
// 	}

// 	// users
// 	_, err = r.users().Indexes().CreateMany(ctx, []mongo.IndexModel{
// 		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
// 		{Keys: bson.D{{Key: "username", Value: 1}}},
// 	})
// 	return err
// }

func (r *RoomRepository) GetUnread(ctx context.Context, roomID, userID primitive.ObjectID) int64 {
	var doc struct {
		Unread int64 `bson:"unread"`
	}
	_ = r.memberships().FindOne(ctx, bson.M{"roomId": roomID, "userId": userID},
		options.FindOne().SetProjection(bson.M{"unread": 1})).Decode(&doc)
	return doc.Unread
}

func (r *RoomRepository) ListRoomsOfUserSorted(
	ctx context.Context, me primitive.ObjectID, skip, limit int,
) ([]models.RoomModel, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cur, err := r.rooms().Find(
		ctx,
		bson.M{"participants": me}, // filter theo user
		options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}). // sort theo last activity
										SetSkip(int64(skip)).
										SetLimit(int64(limit)),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.RoomModel
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *RoomRepository) SearchRoomsOfUserSorted(
	ctx context.Context, me primitive.ObjectID, q string, skip, limit int,
) ([]models.RoomModel, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	q = strings.TrimSpace(q)

	// nếu q rỗng → tái dùng list thường
	if q == "" {
		return r.ListRoomsOfUserSorted(ctx, me, skip, limit)
	}

	// keyword đã normalize ở DB (name_norm / username_norm) => lower-case (bạn đã strip accents khi lưu)
	qnorm := strings.ToLower(q)
	prefix := "^" + regexp.QuoteMeta(qnorm)

	// NOTE: RoomModel của bạn cần các field: _id, type, name, name_norm(optional),
	// participants, lastMessage, seq, updatedAt, createdAt, avatarUrl(optional), dmKey(optional)
	pipeline := mongo.Pipeline{
		// chỉ các room mà tôi tham gia
		{{Key: "$match", Value: bson.M{"participants": me}}},
		// xác định other user nếu là DM
		{{Key: "$addFields", Value: bson.M{
			"isDM": bson.M{"$eq": bson.A{"$type", models.RoomDM}},
			"other": bson.M{"$first": bson.M{
				"$filter": bson.M{
					"input": "$participants",
					"as":    "p",
					"cond":  bson.M{"$ne": bson.A{"$$p", me}},
				},
			}},
		}}},
		// lấy thông tin other user (để có username_norm cho DM)
		{{Key: "$lookup", Value: bson.M{
			"from":         collUsers,
			"localField":   "other",
			"foreignField": "_id",
			"as":           "otherUser",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$otherUser", "preserveNullAndEmptyArrays": true}}},

		// chọn field để search: group → name_norm; dm → otherUser.username_norm
		{{Key: "$addFields", Value: bson.M{
			"search_norm": bson.M{
				"$cond": bson.A{
					"$isDM",
					"$otherUser.username_norm",
					"$name_norm",
				},
			},
		}}},
		// match prefix (dùng index tốt)
		{{Key: "$match", Value: bson.M{
			"search_norm": bson.M{"$regex": prefix, "$options": "i"},
		}}},
		// sort mới nhất
		{{Key: "$sort", Value: bson.M{"updatedAt": -1}}},
		// chỉ project lại các trường của RoomModel để decode thẳng []models.RoomModel
		{{Key: "$project", Value: bson.M{
			"_id":          1,
			"type":         1,
			"name":         1,
			"name_norm":    1, // nếu có trong model
			"participants": 1,
			"lastMessage":  1,
			"seq":          1,
			"updatedAt":    1,
			"createdAt":    1,
			"avatarUrl":    1, // nếu có trong model
			"dmKey":        1, // nếu có trong model
		}}},
		{{Key: "$skip", Value: skip}},
		{{Key: "$limit", Value: limit}},
	}

	cur, err := r.rooms().Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.RoomModel
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *RoomRepository) FindRoomsByIDsSorted(ctx context.Context, ids []primitive.ObjectID) ([]models.RoomModel, error) {
	if len(ids) == 0 {
		return []models.RoomModel{}, nil
	}
	cur, err := r.rooms().Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []models.RoomModel
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *RoomRepository) FindDMRoomIDsForPairs(
	ctx context.Context, me primitive.ObjectID, others []primitive.ObjectID,
) (map[primitive.ObjectID]primitive.ObjectID, error) {
	if len(others) == 0 {
		return map[primitive.ObjectID]primitive.ObjectID{}, nil
	}

	// rooms DM có participants chứa cả me và other
	// dùng aggregation lọc DM và participants
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"type":         models.RoomDM,
			"participants": me,
		}}},
		{{Key: "$project", Value: bson.M{
			"_id": 1, "participants": 1,
		}}},
		{{Key: "$addFields", Value: bson.M{
			"other": bson.M{"$filter": bson.M{
				"input": "$participants",
				"as":    "p",
				"cond":  bson.M{"$ne": []interface{}{"$$p", me}},
			}},
		}}},
		{{Key: "$unwind", Value: "$other"}},
		{{Key: "$match", Value: bson.M{"other": bson.M{"$in": others}}}},
		{{Key: "$project", Value: bson.M{"_id": 1, "other": 1}}},
	}

	cur, err := r.rooms().Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	result := make(map[primitive.ObjectID]primitive.ObjectID)
	for cur.Next(ctx) {
		var doc struct {
			ID    primitive.ObjectID `bson:"_id"`
			Other primitive.ObjectID `bson:"other"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		result[doc.Other] = doc.ID // map[otherUserID]roomID
	}
	return result, cur.Err()
}
