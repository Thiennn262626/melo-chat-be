package mappers

import (
	"melo-chat-be/core/entities"
	"melo-chat-be/core/models"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func UserModelToEntity(m *models.UserModel) *entities.User {
	return &entities.User{
		ID:        m.ID.Hex(),
		Name:      m.Username,
		Email:     m.Email,
		Avatar:    m.AvatarURL,
		Gender:    m.Gender,
		Bio:       m.Bio,
		DOB:       formatDate(m.DOB),
		Status:    m.Status,
		LastLogin: formatDate(&m.LastLogin),
	}
}

// Helpers: ObjectID → hex string an toàn
func oidHex(oid primitive.ObjectID) string {
	if oid.IsZero() {
		return ""
	}
	return oid.Hex()
}

func MapUserBrief(u *models.UserModel) *entities.UserBrief {
	return &entities.UserBrief{
		ID:     oidHex(u.ID),
		Name:   u.Username,
		Avatar: u.AvatarURL,
	}
}

func MapLastMessage(m *models.LastMessageModel) *entities.LastMessage {
	if m == nil {
		return nil
	}
	return &entities.LastMessage{
		ID:        oidHex(m.ID),
		Sender:    entities.UserBrief{ID: oidHex(m.SenderID), Name: m.SenderName, Avatar: m.SenderAvatar},
		Snippet:   m.Snippet,
		CreatedAt: m.CreatedAt,
	}
}

func MapRoomModel(r models.RoomModel, participants []models.UserModel) *entities.RoomSummary {
	br := make([]entities.UserBrief, 0, len(participants))
	for _, p := range participants {
		br = append(br, *MapUserBrief(&p))
	}
	return &entities.RoomSummary{
		ID:           oidHex(r.ID),
		Type:         entities.RoomType(r.Type),
		Name:         r.Name,
		Participants: br,
		LastMessage:  MapLastMessage(r.LastMessage),
		Unread:       0, // sẽ set từ Membership khi build response
		UpdatedAt:    r.UpdatedAt,
	}
}

func MapAttachmentModel(a models.AttachmentModel) *entities.Attachment {
	return &entities.Attachment{
		ID:        oidHex(a.ID),
		RoomID:    oidHex(a.RoomID),
		MessageID: oidHex(a.MessageID),
		Kind:      a.Kind,
		URL:       a.URL,
		Size:      a.Size,
	}
}

// func MapMessageModel(m models.MessageModel, sender models.UserModel, atts []models.AttachmentModel) *entities.Message {
// 	att := make([]entities.Attachment, 0, len(atts))
// 	for _, a := range atts {
// 		att = append(att, *MapAttachmentModel(a))
// 	}
// 	var reply *entities.ReplyInfo
// 	if m.ReplyTo != nil {
// 		reply = &entities.ReplyInfo{
// 			MsgID: oidHex(m.ReplyTo.MsgID),
// 			Snip:  m.ReplyTo.Snip,
// 			Sid:   oidHex(m.ReplyTo.Sid),
// 			Ts:    m.ReplyTo.Ts,
// 		}
// 	}
// 	return &entities.Message{
// 		ID:            oidHex(m.ID),
// 		RoomID:        oidHex(m.RoomID),
// 		Seq:           m.Seq,
// 		Type:          entities.MessageType(m.Type),
// 		Sender:        *MapUserBrief(&sender),
// 		Text:          m.Text,
// 		Attachments:   att,
// 		CreatedAt:     m.CreatedAt,
// 		EditedAt:      m.EditedAt,
// 		DeletedForAll: m.DeletedForAll,
// 		Reactions:     m.Reactions,
// 		ReplyTo:       reply,
// 	}
// }

func formatDate(d *time.Time) string {
	if d == nil {
		return ""
	}
	return d.Format("2006-01-02")
}
