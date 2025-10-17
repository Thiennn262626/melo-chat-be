package ws

import "encoding/json"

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

func MustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
