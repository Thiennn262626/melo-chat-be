package models

import "encoding/json"

type WSMessage struct {
	Type    string          `json:"type"` // "auth", "chat", "refresh_token", ...
	Payload json.RawMessage `json:"payload"`
}

type AuthPayload struct {
	AccessToken string `json:"access_token"`
}

type ChatPayload struct {
	ToUserID string `json:"to"`
	Message  string `json:"message"`
}

type RefreshTokenPayload struct {
	RefreshToken string `json:"refresh_token"`
}

type ErrorMessage struct {
	Message string `json:"message"`
}
