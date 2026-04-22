package entities

import "melo-chat-be/internal/models"

type User struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Email     string        `json:"email"`
	Avatar    string        `json:"avatar_url"`
	Gender    models.Gender `json:"gender"`
	Bio       string        `json:"bio"`
	DOB       string        `json:"dob"`
	Status    string        `json:"status"`
	LastLogin string        `json:"last_login"`
}

// Dùng trong list participants, sender...
type UserBrief struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar_url"`
}

type UserSearchItem struct {
	User     UserBrief `json:"user"`
	DMRoomID string    `json:"dm_room_id,omitempty"`
}
type UserSearchPage struct {
	Items []UserSearchItem `json:"items"`
	Meta  PageMeta         `json:"meta"`
}
