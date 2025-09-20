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

type Attachment struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	TenantID  string             `bson:"tenantId,omitempty"`
	MessageID primitive.ObjectID `bson:"messageId"`
	Kind      string             `bson:"kind"` // image/pdf/…
	URL       string             `bson:"url"`
	Size      int64              `bson:"size"`
	CreatedAt time.Time          `bson:"createdAt"`
}

type MessageItem struct {
	ID       primitive.ObjectID `bson:"_id"` // <— gán _id cho từng item (rất nên)
	Seq      int64              `bson:"seq"` // số thứ tự trong room (để phân trang)
	SenderID primitive.ObjectID `bson:"sid"`
	Text     string             `bson:"txt,omitempty"`
	Ts       time.Time          `bson:"ts"`
	// các cờ thao tác
	DeletedForAll bool       `bson:"delAll,omitempty"`
	EditedAt      *time.Time `bson:"editedAt,omitempty"`
	// (tuỳ) aggregate reactions
	Reactions map[string]int `bson:"rx,omitempty"` // ":thumbsup:": 12, ...
	// (tuỳ) reply info (denorm để render nhanh)
	ReplyTo *struct {
		MsgID primitive.ObjectID `bson:"mid"`
		Snip  string             `bson:"snip"`
		Sid   primitive.ObjectID `bson:"sid"`
		Ts    time.Time          `bson:"ts"`
	} `bson:"replyTo,omitempty"`
}

type RoomPage struct {
	ID      primitive.ObjectID `bson:"_id,omitempty"`
	RoomID  primitive.ObjectID `bson:"roomId"`
	PageNo  int64              `bson:"pageNo"`
	SSeq    int64              `bson:"sSeq"` // start seq
	ESeq    int64              `bson:"eSeq"` // end seq
	Items   []MessageItem      `bson:"items"`
	Created time.Time          `bson:"createdAt"`
}
type HideFlag struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	TenantID  string             `bson:"tenantId,omitempty"`
	UserID    primitive.ObjectID `bson:"userId"`
	RoomID    primitive.ObjectID `bson:"roomId"`
	MessageID primitive.ObjectID `bson:"messageId"` // nếu Page/Bucket: items._id
	Seq       int64              `bson:"seq"`
	CreatedAt time.Time          `bson:"createdAt"`
}
