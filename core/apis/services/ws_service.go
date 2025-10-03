package services

import (
	"context"
	"errors"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/helpers"
	"melo-chat-be/core/models"
	"melo-chat-be/core/utils"
	"sort"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WSService struct {
	Repo  *repositories.ChatRepository
	Redis *utils.R
}

func NewWSService(repo *repositories.ChatRepository, redis *utils.R) *WSService {
	return &WSService{Repo: repo, Redis: redis}
}

// SaveMessage nhận request từ FE (REST hoặc WS) và trả về Message đã lưu (entities)
func (s *WSService) SaveMessage(ctx context.Context, sender_id string, req entities.SendMessageRequest) (entities.Message, error) {
	var out entities.Message

	roomID, err := helpers.Oid(req.RoomID)
	if err != nil {
		return out, err
	}
	// Valid tối thiểu
	if req.Type == entities.MsgText && strings.TrimSpace(req.Text) == "" {
		return out, errors.New("text required")
	}
	if req.Type == "" {
		req.Type = entities.MsgText
	}

	// 1) Cấp phát seq atomically trên room
	seq, err := (*s.Repo).IncRoomSeq(ctx, roomID)
	if err != nil {
		return out, err
	}

	// 2) Build model.Message
	senderID := primitive.NilObjectID
	if sender_id != "" {
		senderID, _ = helpers.Oid(sender_id) // nếu bạn truyền sender trong req; nếu không, lấy từ context
	}
	msgModel := &models.MessageModel{
		RoomID:        roomID,
		Seq:           seq,
		Type:          models.MessageType(req.Type),
		SenderID:      senderID,
		Text:          req.Text,
		CreatedAt:     helpers.Now(),
		DeletedForAll: false,
		Reactions:     map[string]int{},
	}
	// (tuỳ) gắn ReplyTo/Attachments nếu có trong req

	// 3) Lưu DB
	saved, err := (*s.Repo).InsertMessage(ctx, msgModel)
	if err != nil {
		return out, err
	}

	// 4) Update lastMessage + updatedAt
	lm := &models.LastMessageModel{
		ID:        saved.ID,
		SenderID:  saved.SenderID,
		Snippet:   helpers.SnippetFrom(saved.Text, saved.Type == models.MsgFile),
		CreatedAt: saved.CreatedAt,
		// SenderName/SenderAvatar có thể denorm sau nếu cần
	}
	if err := (*s.Repo).UpdateRoomLastMessage(ctx, roomID, lm, saved.CreatedAt); err != nil {
		return out, err
	}

	// 5) Tăng unread cho mọi thành viên khác
	if !senderID.IsZero() {
		_ = (*s.Repo).IncUnreadExcept(ctx, roomID, senderID, 1)
	}

	// 6) Map sang entities để trả về
	// (nếu FE cần sender brief)
	var sender models.UserModel
	if !senderID.IsZero() {
		users, _ := (*s.Repo).FindUsersByIDs(ctx, []primitive.ObjectID{senderID})
		if len(users) > 0 {
			sender = users[0]
		}
	}
	out = entities.Message{
		ID:     saved.ID.Hex(),
		RoomID: saved.RoomID.Hex(),
		Seq:    saved.Seq,
		Type:   entities.MessageType(saved.Type),
		Sender: entities.UserBrief{
			ID:     sender.ID.Hex(),
			Name:   sender.Username,
			Avatar: sender.AvatarURL,
		},
		Text:      saved.Text,
		CreatedAt: saved.CreatedAt,
		// EditedAt / DeletedForAll / Reactions / ReplyTo / Attachments: tuỳ bạn map tiếp
	}

	// 7) (Tuỳ chọn) Publish Redis notify (multi-node)
	// if s.Redis != nil {
	//   _ = s.Redis.PublishJSON(ctx, "room:"+out.RoomID, map[string]any{
	//     "type": "chat:receive",
	//     "payload": out,
	//   })
	// }

	return out, nil
}
func (s *WSService) LoadRecentMessages(ctx context.Context, conversationID string, limit int) ([]entities.Message, error) {
	roomID, err := helpers.Oid(conversationID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 1000 {
		limit = 50
	}

	// 1) Lấy theo seq desc (nhanh cho “load more” ngược)
	ms, err := (*s.Repo).LoadRecentMessagesBySeqDesc(ctx, roomID, limit)
	if err != nil {
		return nil, err
	}

	// 2) Batch lấy thông tin sender để map UserBrief (optional)
	senderIDs := make(map[primitive.ObjectID]struct{})
	for _, m := range ms {
		if !m.SenderID.IsZero() {
			senderIDs[m.SenderID] = struct{}{}
		}
	}
	var idList []primitive.ObjectID
	for id := range senderIDs {
		idList = append(idList, id)
	}
	var senders map[primitive.ObjectID]models.UserModel
	if len(idList) > 0 {
		us, _ := (*s.Repo).FindUsersByIDs(ctx, idList)
		senders = make(map[primitive.ObjectID]models.UserModel, len(us))
		for _, u := range us {
			senders[u.ID] = u
		}
	}

	// 3) Map sang entities
	out := make([]entities.Message, 0, len(ms))
	for _, m := range ms {
		sb := entities.UserBrief{}
		if u, ok := senders[m.SenderID]; ok {
			sb = entities.UserBrief{ID: u.ID.Hex(), Name: u.Username, Avatar: u.AvatarURL}
		}
		out = append(out, entities.Message{
			ID:        m.ID.Hex(),
			RoomID:    m.RoomID.Hex(),
			Seq:       m.Seq,
			Type:      entities.MessageType(m.Type),
			Sender:    sb,
			Text:      m.Text,
			CreatedAt: m.CreatedAt,
			EditedAt:  m.EditedAt,
			// ReplyTo/Attachments/Reactions nếu bạn có
		})
	}

	// 4) Trả theo thứ tự cũ→mới để render
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out, nil
}
func (s *WSService) CreateRoom(ctx context.Context, r entities.CreateRoomRequest) (entities.RoomSummary, error) {
	var out entities.RoomSummary

	if r.Type != entities.RoomDM && r.Type != entities.RoomGroup {
		return out, errors.New("invalid room type")
	}
	if len(r.ParticipantIDs) < 2 {
		return out, errors.New("at least 2 participants")
	}

	// 1) Parse participant IDs
	pids := make([]primitive.ObjectID, 0, len(r.ParticipantIDs))
	for _, pid := range r.ParticipantIDs {
		oidv, err := helpers.Oid(pid)
		if err != nil {
			return out, err
		}
		pids = append(pids, oidv)
	}

	// 2) Nếu DM: check tồn tại theo dmKey
	var dmKey string
	if r.Type == entities.RoomDM {
		if len(pids) != 2 {
			return out, errors.New("dm requires exactly 2 participants")
		}
		dmKey = helpers.DMKeyOf(pids[0], pids[1])
		if exist, _ := (*s.Repo).FindDMRoomByKey(ctx, dmKey); exist != nil {
			// Map ra RoomSummary từ room có sẵn
			users, _ := (*s.Repo).FindUsersByIDs(ctx, pids)
			out = mapRoomSummaryFromModel(exist, users, 0) // Unread sẽ set từ Membership trong controller/UC
			return out, nil
		}
	}

	// 3) Tạo room mới
	nowT := helpers.Now()
	room := &models.RoomModel{
		Type:         models.RoomType(r.Type),
		Name:         r.Name,
		Participants: pids,
		DMKey:        dmKey,
		Seq:          0,
		UpdatedAt:    nowT,
		CreatedAt:    nowT,
	}
	created, err := (*s.Repo).CreateRoom(ctx, room)
	if err != nil {
		return out, err
	}

	// 4) Tạo memberships cho các participant (Unread=0, LastReadSeq=0)
	// TODO: nếu repo bạn quản membership riêng, tạo tại đây
	// _ = (*s.Repo).InitMemberships(ctx, created.ID, pids)

	// 5) Map sang DTO
	users, _ := (*s.Repo).FindUsersByIDs(ctx, pids)
	out = mapRoomSummaryFromModel(created, users, 0)
	return out, nil
}

// map helper (tương tự phần entities mapper bạn có)
func mapRoomSummaryFromModel(r *models.RoomModel, participants []models.UserModel, unread int64) entities.RoomSummary {
	pb := make([]entities.UserBrief, 0, len(participants))
	for _, u := range participants {
		pb = append(pb, entities.UserBrief{
			ID:     u.ID.Hex(),
			Name:   u.Username,
			Avatar: u.AvatarURL,
		})
	}
	var lm *entities.LastMessage
	if r.LastMessage != nil {
		lm = &entities.LastMessage{
			ID: r.LastMessage.ID.Hex(),
			Sender: entities.UserBrief{
				ID:     r.LastMessage.SenderID.Hex(),
				Name:   r.LastMessage.SenderName,
				Avatar: r.LastMessage.SenderAvatar,
			},
			Snippet:   r.LastMessage.Snippet,
			CreatedAt: r.LastMessage.CreatedAt,
		}
	}
	return entities.RoomSummary{
		ID:           r.ID.Hex(),
		Type:         entities.RoomType(r.Type),
		Name:         r.Name,
		Participants: pb,
		LastMessage:  lm,
		Unread:       unread,
		UpdatedAt:    r.UpdatedAt,
	}
}
