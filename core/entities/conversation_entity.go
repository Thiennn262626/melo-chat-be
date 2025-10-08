package entities

import (
	"time"
)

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
	Type         RoomType     `json:"type"` // dm|group
	Name         string       `json:"name,omitempty"`
	AvatarURL    string       `json:"avatar_url,omitempty"` // group
	Seq          int64        `json:"seq"`                  // seq lớn nhất đã cấp phát
	Participants []UserBrief  `json:"participants"`         // DM: 2 người
	LastMessage  *LastMessage `json:"last_message,omitempty"`
	Unread       int64        `json:"unread"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

type MembershipLite struct {
	Role        Role      `json:"role"`
	LastReadSeq int64     `json:"last_read_seq"`
	LastReadAt  time.Time `json:"last_read_at"`
	Unread      int64     `json:"unread"`
}

// Chi tiết room (nếu cần mở rộng sau này)
type RoomDetail struct {
	ID           string         `json:"id"`
	Type         RoomType       `json:"type"`
	Name         string         `json:"name,omitempty"`
	Participants []UserBrief    `json:"participants"`
	LastMessage  *LastMessage   `json:"last_message,omitempty"`
	Me           MembershipLite `json:"me"` // trạng thái của "tôi" trong room
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// helper đổi tên DM = tên người còn lại
func (r *RoomDetail) UpdateRoomNameForDM(meID string) {
	if r == nil || r.Type != RoomDM {
		return
	}
	if len(r.Participants) == 2 {
		if r.Participants[0].ID == meID {
			if r.Participants[1].Name != "" {
				r.Name = r.Participants[1].Name
			}
		} else {
			if r.Participants[0].Name != "" {
				r.Name = r.Participants[0].Name
			}
		}
	} else {
		for _, p := range r.Participants {
			if p.ID != meID && p.Name != "" {
				r.Name = p.Name
				break
			}
		}
	}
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

func (r *RoomSummary) UpdateRoomName(meID string) *RoomSummary {
	if r == nil || r.Type != RoomDM {
		return r
	}
	// DM: participants phải có 2 người, nhưng vẫn phòng hờ
	switch n := len(r.Participants); n {
	case 2:
		p0, p1 := r.Participants[0], r.Participants[1]
		if p0.ID == meID {
			r.Name = firstNonEmpty(p1.Name, r.Name)
		} else if p1.ID == meID {
			r.Name = firstNonEmpty(p0.Name, r.Name)
		} else {
			// không khớp meID (trường hợp dữ liệu lạ) → lấy tên đầu tiên
			r.Name = firstNonEmpty(p0.Name, r.Name)
		}
	default:
		// fallback: tìm participant khác meID
		for _, p := range r.Participants {
			if p.ID != meID && p.Name != "" {
				r.Name = p.Name
				break
			}
		}
	}
	return r
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
