package entities

import "time"

type MessageType string

const (
	MsgText MessageType = "text"
	MsgFile MessageType = "file"
)

type SendMessageRequest struct {
	RoomID       string      `json:"room_id"`
	ClientTempId string      `json:"client_temp_id"`
	Type         MessageType `json:"type"` // text|file
	Text         string      `json:"text,omitempty"`
	// nếu upload qua REST: danh sách attachment meta sau khi upload xong
	Attachments []Attachment `json:"attachments,omitempty"`
	// reply
	ReplyToMsgID string `json:"reply_to_msg_id,omitempty"`
}

type Attachment struct {
	ID     string `json:"id"`
	RoomID string `json:"room_id"`
	// MessageID có thể bỏ khi trả trong message
	// MessageID string `json:"message_id,omitempty"`
	Kind string `json:"kind"` // image/pdf/...
	URL  string `json:"url"`
	Size int64  `json:"size"`
	// metadata bổ sung nếu cần (width/height/mime...)
}

type ReplyInfo struct {
	MsgID string    `json:"msg_id"`
	Snip  string    `json:"snippet"`
	Sid   string    `json:"sender_id"`
	Ts    time.Time `json:"timestamp"`
}

// DTO trả xuống FE
type Message struct {
	ID            string         `json:"id"`
	ClientTempId  string         `json:"client_temp_id"`
	RoomID        string         `json:"room_id"`
	Seq           int64          `json:"seq"`
	Type          MessageType    `json:"type"`  // text|file
	IsMe          bool           `json:"is_me"` // 👈 thêm
	Sender        UserBrief      `json:"sender"`
	Text          string         `json:"text,omitempty"`
	Attachments   []Attachment   `json:"attachments,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	EditedAt      *time.Time     `json:"edited_at,omitempty"`
	DeletedForAll bool           `json:"deleted_for_all,omitempty"`
	Reactions     map[string]int `json:"reactions,omitempty"`
	ReplyTo       *ReplyInfo     `json:"reply_to,omitempty"`
}

type MessageAndMemberIds struct {
	Message   Message
	MemberIds []string
}
