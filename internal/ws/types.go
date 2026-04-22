package ws

import (
	"encoding/json"
	"melo-chat-be/internal/entities"
	"time"
)

type EventType string

const (
	// Control
	Ping     EventType = "ping"
	Pong     EventType = "pong"
	Ready    EventType = "ready"
	ErrorEvt EventType = "error"

	// User/session
	UserJoin EventType = "user:join"
	UserOK   EventType = "user:ok"

	// Room
	RoomJoin   EventType = "room:join"
	RoomOK     EventType = "room:ok"
	RoomLeave  EventType = "room:leave"
	RoomLeft   EventType = "room:left"
	RoomNotify EventType = "room:notify"

	// Chat/messages
	ChatSend    EventType = "chat:send"
	ChatAck     EventType = "chat:ack"
	ChatReceive EventType = "chat:receive"
	ChatErr     EventType = "chat:err"
)

type Envelope struct {
	V     int             `json:"v,omitempty"`
	Type  EventType       `json:"type" binding:"omitempty,oneof=male female transgender cisgender"`
	Data  json.RawMessage `json:"data,omitempty"`
	ReqID string          `json:"reqId,omitempty"` // optional: map ack/error
	TS    int64           `json:"ts,omitempty"`
}

type RoomPayload struct {
	RoomID string `json:"room_id"`
}

type (
	ChatBaseData struct {
		MessageID string    `json:"message_id"`
		RoomID    string    `json:"room_id"`
		CreatedAt time.Time `json:"created_at"`
	}
	ChatAckData struct {
		ChatBaseData
		ClientTempId string `json:"client_temp_id"`
	}
	ChatReceiveData struct {
		ChatAckData
		Sender entities.UserBrief `json:"sender"`
		Seq    int64              `json:"seq"`
		Type   string             `json:"type"` // text|file
		Text   string             `json:"text,omitempty"`
	}
	ChatRoomNotify struct {
		ChatBaseData
		SenderID  string `json:"sender_id"`
		Seq       int64  `json:"seq"`
		Snippet   string `json:"snippet"`
		UnreadInc int    `json:"unread_inc"`
	}
)

func MustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
