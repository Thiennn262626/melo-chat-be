package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RoomType string

const (
	RoomDM    RoomType = "dm"
	RoomGroup RoomType = "group"
)

type LastMessage struct {
	ID        primitive.ObjectID `bson:"_id"`
	SenderID  primitive.ObjectID `bson:"senderId"`
	Snippet   string             `bson:"snippet"` // 50-100 chars
	CreatedAt time.Time          `bson:"createdAt"`
	// denorm 1 số field để render nhanh
	SenderName   string `bson:"senderName,omitempty"`
	SenderAvatar string `bson:"senderAvatar,omitempty"`
}

type Room struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	TenantID string             `bson:"tenantId,omitempty"`
	Type     RoomType           `bson:"type"`           // dm/group
	Name     string             `bson:"name,omitempty"` // group
	// Với DM: lưu 2 userId để tìm phòng nhanh
	DM *struct {
		A primitive.ObjectID `bson:"a"`
		B primitive.ObjectID `bson:"b"`
	} `bson:"dm,omitempty"`
	// Với group
	LastReadSeq int64        `bson:"lastReadSeq"` // seq lớn nhất user đã thấy
	LastMessage *LastMessage `bson:"lastMessage,omitempty"`
	UpdatedAt   time.Time    `bson:"updatedAt"`
	CreatedAt   time.Time    `bson:"createdAt"`
}

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type Membership struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	TenantID   string             `bson:"tenantId,omitempty"`
	RoomID     primitive.ObjectID `bson:"roomId"`
	UserID     primitive.ObjectID `bson:"userId"`
	Role       Role               `bson:"role"`
	LastReadAt time.Time          `bson:"lastReadAt"`
	Unread     int64              `bson:"unread"` // counter tối ưu hiển thị
	JoinedAt   time.Time          `bson:"joinedAt"`
}
