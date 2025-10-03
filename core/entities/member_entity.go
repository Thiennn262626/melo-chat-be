package entities

import (
	"time"
)

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type Membership struct {
	RoomID      string    `json:"room_id"`
	UserID      string    `json:"user_id"`
	Role        Role      `json:"role"`
	LastReadSeq int64     `json:"last_read_seq"`
	LastReadAt  time.Time `json:"last_read_at"`
	Unread      int64     `json:"unread"`
	JoinedAt    time.Time `json:"joined_at"`
}
