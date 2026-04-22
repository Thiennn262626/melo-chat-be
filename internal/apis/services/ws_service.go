package services

import (
	"context"
	"errors"
	"math"
	"melo-chat-be/internal/apis/repositories"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/helpers"
	"melo-chat-be/internal/models"
	"melo-chat-be/internal/utils"
	"melo-chat-be/internal/ws"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrForbidden = errors.New("forbidden")
	ErrNotFound  = errors.New("not_found")
)

type WSService struct {
	RoomRepo *repositories.RoomRepository
	MessRepo *repositories.MessageRepository
	UserRepo *repositories.UserRepository
	Redis    *utils.R
	Hub      *ws.Hub
}

func NewWSService(roomRepo *repositories.RoomRepository, messRepo *repositories.MessageRepository, userRepo *repositories.UserRepository, redis *utils.R) *WSService {
	return &WSService{RoomRepo: roomRepo, MessRepo: messRepo, UserRepo: userRepo, Redis: redis, Hub: nil}
}
func (s *WSService) SetHub(h *ws.Hub) {
	s.Hub = h
}

func (s *WSService) SaveMessageAndGetIDsMembers(ctx context.Context, sender_id string, req entities.SendMessageRequest) (entities.MessageAndMemberIds, error) {
	var result entities.MessageAndMemberIds
	var out []string

	meID, err := helpers.Oid(sender_id)
	if err != nil {
		return result, err
	}
	roomID, err := helpers.Oid(req.RoomID)
	if err != nil {
		return result, err
	}

	// 1) room
	rm, err := s.RoomRepo.FindRoomByID(ctx, roomID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return result, ErrNotFound
		}
		return result, err
	}

	// 2) kiểm tra membership của tôi
	_, err = s.UserRepo.FindMembershipOfUser(ctx, roomID, meID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return result, ErrForbidden
		}
		return result, err
	}

	message, err := s.SaveMessage(ctx, sender_id, req)
	if err != nil {
		return result, err
	}
	result.Message = message

	for _, v := range rm.Participants {
		uid := v.Hex()
		if uid != sender_id {
			out = append(out, uid)
		}
	}
	result.MemberIds = out

	return result, nil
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
	seq, err := (*s.RoomRepo).IncRoomSeq(ctx, roomID)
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
	saved, err := (*s.MessRepo).InsertMessage(ctx, msgModel)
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
	if err := (*s.RoomRepo).UpdateRoomLastMessage(ctx, roomID, lm, saved.CreatedAt); err != nil {
		return out, err
	}

	// 5) Tăng unread cho mọi thành viên khác
	if !senderID.IsZero() {
		_ = (*s.RoomRepo).IncUnreadExcept(ctx, roomID, senderID, 1)
	}

	// 6) Map sang entities để trả về
	// (nếu FE cần sender brief)
	var sender models.UserModel
	if !senderID.IsZero() {
		users, _ := (*s.UserRepo).FindUsersByIDs(ctx, []primitive.ObjectID{senderID})
		if len(users) > 0 {
			sender = users[0]
		}
	}
	out = entities.Message{
		ID:           saved.ID.Hex(),
		ClientTempId: req.ClientTempId,
		RoomID:       saved.RoomID.Hex(),
		Seq:          saved.Seq,
		Type:         entities.MessageType(saved.Type),
		IsMe:         true,
		Sender: entities.UserBrief{
			ID:     sender.ID.Hex(),
			Name:   sender.Username,
			Avatar: sender.AvatarURL,
		},
		Text:      saved.Text,
		CreatedAt: saved.CreatedAt,
		// EditedAt / DeletedForAll / Reactions / ReplyTo / Attachments: tuỳ bạn map tiếp
	}

	return out, nil
}

func (s *WSService) GetMessages(
	ctx context.Context,
	meHex string,
	roomHex string,
	beforeSeq int64,
	limit int,
) (entities.MessagesPage, error) {

	var out entities.MessagesPage

	meID, err := helpers.Oid(meHex)
	if err != nil {
		return out, err
	}
	roomID, err := helpers.Oid(roomHex)
	if err != nil {
		return out, err
	}

	// 1) check tôi có trong room không
	ok, err := s.RoomRepo.IsMember(ctx, roomID, meID)
	if err != nil {
		return out, err
	}
	if !ok {
		return out, ErrForbidden
	}

	// 2) phân trang: nếu before_seq = 0 => lấy mới nhất
	msgModels, err := s.MessRepo.ListByRoomBeforeSeqDesc(ctx, roomID, beforeSeq, limit)
	if err != nil {
		return out, err
	}

	// 3) batch lấy sender brief
	senderSet := make(map[primitive.ObjectID]struct{})
	for _, m := range msgModels {
		if !m.SenderID.IsZero() {
			senderSet[m.SenderID] = struct{}{}
		}
	}
	senderIDs := make([]primitive.ObjectID, 0, len(senderSet))
	for id := range senderSet {
		senderIDs = append(senderIDs, id)
	}
	usersMap := map[primitive.ObjectID]models.UserModel{}
	if len(senderIDs) > 0 {
		users, _ := s.UserRepo.FindUsersByIDs(ctx, senderIDs)
		for _, u := range users {
			usersMap[u.ID] = u
		}
	}

	// 4) map DTO (đang là seq desc), sau đó đảo lại cũ→mới
	items := make([]entities.Message, 0, len(msgModels))
	var minSeq int64 = math.MaxInt64
	for _, m := range msgModels {
		if m.Seq < minSeq {
			minSeq = m.Seq
		}
		u := usersMap[m.SenderID]
		items = append(items, entities.Message{
			ID:     m.ID.Hex(),
			RoomID: m.RoomID.Hex(),
			Seq:    m.Seq,
			Type:   entities.MessageType(m.Type),
			IsMe:   u.ID.Hex() == meHex,
			Sender: entities.UserBrief{
				ID:     u.ID.Hex(),
				Name:   u.Username,
				Avatar: u.AvatarURL,
			},
			Text:      m.Text,
			CreatedAt: m.CreatedAt,
			EditedAt:  m.EditedAt,
		})
	}
	// đảo lại để FE render theo thời gian tăng dần
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}

	// 5) meta: has_more nếu đủ limit; next = minSeq (dùng làm before_seq tiếp theo)
	hasMore := len(msgModels) == limit
	next := ""
	if hasMore && minSeq != math.MaxInt64 {
		next = strconv.FormatInt(minSeq, 10)
	}
	out = entities.MessagesPage{
		Items: items,
		Meta:  entities.PageMeta{HasMore: hasMore, Next: next},
	}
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
		AvatarURL:    r.AvatarURL,
		Seq:          r.Seq,
		Participants: pb,
		LastMessage:  lm,
		Unread:       unread,
		UpdatedAt:    r.UpdatedAt,
	}
}
