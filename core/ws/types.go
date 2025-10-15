package ws

import "encoding/json"

type Envelope struct {
	V    int             `json:"v,omitempty"`
	Type string          `json:"type"` // "user:join" | "room:join" | "chat:send" | "ping" ...
	Data json.RawMessage `json:"data,omitempty"`
}

// Payloads
type UserJoinPayload struct {
	UserID string `json:"userId"`
}

type RoomPayload struct {
	RoomID string `json:"roomId"`
}
