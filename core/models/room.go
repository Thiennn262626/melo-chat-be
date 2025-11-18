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

type LastMessageModel struct {
	ID           primitive.ObjectID `bson:"_id"`
	SenderID     primitive.ObjectID `bson:"senderId"`
	Snippet      string             `bson:"snippet"` // 50-100 chars hoặc "[file]" nếu là file
	CreatedAt    time.Time          `bson:"createdAt"`
	SenderName   string             `bson:"senderName,omitempty"`   // denorm để render nhanh
	SenderAvatar string             `bson:"senderAvatar,omitempty"` // denorm
}

type RoomModel struct {
	ID           primitive.ObjectID   `bson:"_id,omitempty"`
	Type         RoomType             `bson:"type"`                // dm/group
	Name         string               `bson:"name,omitempty"`      // group
	AvatarURL    string               `bson:"avatarUrl,omitempty"` // group
	Participants []primitive.ObjectID `bson:"participants"`        // DM: đúng 2 user
	DMKey        string               `bson:"dmKey,omitempty"`     // "uidA|uidB" (chỉ DM)
	Seq          int64                `bson:"seq"`                 // seq lớn nhất đã cấp phát
	LastMessage  *LastMessageModel    `bson:"lastMessage,omitempty"`
	UpdatedAt    time.Time            `bson:"updatedAt"`
	CreatedAt    time.Time            `bson:"createdAt"`
}

// Index gợi ý:
// rooms: { type: 1, dmKey: 1 } unique (chỉ áp cho DM)
// rooms: { updatedAt: -1 }
// rooms: { participants: 1 } (multiKey, hỗ trợ find by member)

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type MembershipModel struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	RoomID      primitive.ObjectID `bson:"roomId"`
	UserID      primitive.ObjectID `bson:"userId"`
	NickName    string             `bson:"nickName,omitempty"`
	Role        Role               `bson:"role"`
	LastReadSeq int64              `bson:"lastReadSeq"` // đã xem đến seq
	LastReadAt  time.Time          `bson:"lastReadAt"`
	Unread      int64              `bson:"unread"` // denorm cho nhanh
	JoinedAt    time.Time          `bson:"joinedAt"`
}

// Index gợi ý:
// memberships: { roomId: 1, userId: 1 } unique
// memberships: { userId: 1 }
// memberships: { roomId: 1 }
