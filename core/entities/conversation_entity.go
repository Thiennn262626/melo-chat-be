package entities

import "time"

type RoomType string

const (
	RoomDM    RoomType = "dm"
	RoomGroup RoomType = "group"
)

type LastMessage struct {
	ID        string    `json:"id"`
	Sender    UserBrief `json:"sender"`
	Snippet   string    `json:"snippet"`
	CreatedAt time.Time `json:"created_at"`
}

// Tóm tắt hiển thị ở sidebar
type RoomSummary struct {
	ID           string       `json:"id"`
	Type         RoomType     `json:"type"`           // dm|group
	Name         string       `json:"name,omitempty"` // group
	Participants []UserBrief  `json:"participants"`   // DM: 2 người
	LastMessage  *LastMessage `json:"last_message,omitempty"`
	Unread       int64        `json:"unread"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// Chi tiết room (nếu cần mở rộng sau này)
type RoomDetail struct {
	ID           string       `json:"id"`
	Type         RoomType     `json:"type"`
	Name         string       `json:"name,omitempty"`
	Participants []UserBrief  `json:"participants"`
	LastMessage  *LastMessage `json:"last_message,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// Rooms & messages
type CreateRoomRequest struct {
	Type           RoomType `json:"type"` // dm|group
	Name           string   `json:"name,omitempty"`
	ParticipantIDs []string `json:"participant_ids"` // DM: include 2 IDs
}

type SendMessageRequest struct {
	RoomID string      `json:"room_id"`
	Type   MessageType `json:"type"` // text|file
	Text   string      `json:"text,omitempty"`
	// nếu upload qua REST: danh sách attachment meta sau khi upload xong
	Attachments []Attachment `json:"attachments,omitempty"`
	// reply
	ReplyToMsgID string `json:"reply_to_msg_id,omitempty"`
}

func (r *RoomSummary) WithUnread(u int64) RoomSummary {
	r.Unread = u
	return *r
}
