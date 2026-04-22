package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MessageType string

const (
	MsgText MessageType = "text"
	MsgFile MessageType = "file"
)

type AttachmentModel struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	RoomID    primitive.ObjectID `bson:"roomId"`
	MessageID primitive.ObjectID `bson:"messageId"`
	Kind      string             `bson:"kind"` // image/pdf/...
	URL       string             `bson:"url"`
	Size      int64              `bson:"size"`
	CreatedAt time.Time          `bson:"createdAt"`
	// (tuỳ) metadata: width/height, mime, duration...
}

type ReplyInfoModel struct {
	MsgID primitive.ObjectID `bson:"mid"`
	Snip  string             `bson:"snip"`
	Sid   primitive.ObjectID `bson:"sid"`
	Ts    time.Time          `bson:"ts"`
}

type MessageModel struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	RoomID   primitive.ObjectID `bson:"roomId"`
	Seq      int64              `bson:"seq"` // unique per room
	Type     MessageType        `bson:"type"`
	SenderID primitive.ObjectID `bson:"senderId"`
	Text     string             `bson:"text,omitempty"`
	// nếu embed:
	// Attachments []AttachmentMeta `bson:"attachments,omitempty"`
	CreatedAt     time.Time       `bson:"createdAt"`
	EditedAt      *time.Time      `bson:"editedAt,omitempty"`
	DeletedForAll bool            `bson:"deletedForAll,omitempty"`
	Reactions     map[string]int  `bson:"reactions,omitempty"` // ":thumbsup:": 12
	ReplyTo       *ReplyInfoModel `bson:"replyTo,omitempty"`
}

// Index gợi ý:
// messages: { roomId: 1, seq: -1 }  (phân trang lùi/backward pagination rất nhanh)
// messages: { roomId: 1, createdAt: -1 } (tuỳ nhu cầu)
// attachments: { messageId: 1 }, { roomId: 1 }
type HideFlagModel struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId"`
	RoomID    primitive.ObjectID `bson:"roomId"`
	MessageID primitive.ObjectID `bson:"messageId"`
	Seq       int64              `bson:"seq"`
	CreatedAt time.Time          `bson:"createdAt"`
}

// Index gợi ý:
// hideflags: { userId: 1, roomId: 1, messageId: 1 } unique
// hoặc:      { userId: 1, roomId: 1, seq: 1 } unique
