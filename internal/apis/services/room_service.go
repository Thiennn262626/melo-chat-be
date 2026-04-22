package services

import (
	"context"
	"errors"
	"log"
	"melo-chat-be/internal/apis/repositories"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/helpers"
	"melo-chat-be/internal/models"
	"melo-chat-be/internal/utils"
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type RoomService struct {
	RoomRepo *repositories.RoomRepository
	UserRepo *repositories.UserRepository
	Redis    *utils.R
}

func NewRoomService(roomRepo *repositories.RoomRepository, userRepo *repositories.UserRepository, redis *utils.R) *RoomService {
	return &RoomService{RoomRepo: roomRepo, UserRepo: userRepo, Redis: redis}
}

func (s *RoomService) FindDMRoom(ctx context.Context, me, other primitive.ObjectID) (entities.RoomSummary, int64, error) {
	dmKey := helpers.DMKeyOf(me, other)
	r, err := s.RoomRepo.FindDMRoomByKey(ctx, dmKey)
	if err != nil {
		return entities.RoomSummary{}, 0, err
	}

	// lấy participants -> brief
	users, _ := s.UserRepo.FindUsersByIDs(ctx, r.Participants)
	rs := mapRoomSummaryFromModel(r, users, 0)

	// unread của tôi
	unread := s.RoomRepo.GetUnread(ctx, r.ID, me) // repo nhỏ bổ sung
	return rs, unread, nil
}

func (s *RoomService) CreateRoom(ctx context.Context, r entities.CreateRoomRequest) (entities.RoomSummary, error) {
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
		if exist, _ := (*s.RoomRepo).FindDMRoomByKey(ctx, dmKey); exist != nil {
			// Map ra RoomSummary từ room có sẵn
			users, _ := (*s.UserRepo).FindUsersByIDs(ctx, pids)
			out = mapRoomSummaryFromModel(exist, users, 0) // Unread sẽ set từ Membership trong controller/UC

			log.Println("exist room: ", dmKey)
			return out, nil
		}
	}
	log.Println("Tạo room mới")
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
	created, err := (*s.RoomRepo).CreateRoom(ctx, room)
	if err != nil {
		return out, err
	}

	// 4) Tạo memberships cho các participant (Unread=0, LastReadSeq=0)
	// TODO: nếu repo bạn quản membership riêng, tạo tại đây
	memberCount, err := (*s.RoomRepo).InitMemberships(ctx, created.ID, pids)
	if err != nil {
		return out, err
	}
	if memberCount != len(pids) {
		return out, errors.New("failed init members")
	}
	// 5) Map sang DTO
	users, _ := (*s.UserRepo).FindUsersByIDs(ctx, pids)
	out = mapRoomSummaryFromModel(created, users, 0)
	return out, nil
}

func (s *RoomService) ListRoomsOfUser(ctx context.Context, meHex string, skip, limit int) (entities.RoomsPage, error) {
	me, err := helpers.Oid(meHex)
	if err != nil {
		return entities.RoomsPage{}, err
	}
	// // 2) lấy rooms theo ids, sort updatedAt desc
	rooms, err := s.RoomRepo.ListRoomsOfUserSorted(ctx, me, skip, limit)
	if err != nil {
		return entities.RoomsPage{}, err
	}

	// 3) load participants, unread của tôi rồi map
	items := make([]entities.RoomSummary, 0, len(rooms))
	for _, r := range rooms {
		users, _ := s.UserRepo.FindUsersByIDs(ctx, r.Participants)
		rs := mapRoomSummaryFromModel(&r, users, 0)
		rs.Unread = s.RoomRepo.GetUnread(ctx, r.ID, me)
		rs.UpdateRoomName(meHex) // các cuộc hội thoại cá nhân sẽ có tên của người kia
		items = append(items, rs)
	}

	// 4) meta
	hasMore := len(items) == limit
	next := strconv.Itoa(skip + len(items))
	return entities.RoomsPage{
		Items: items,
		Meta:  entities.PageMeta{HasMore: hasMore, Next: next},
	}, nil
}

func (s *RoomService) SearchRoomsOfUser(
	ctx context.Context, meHex, q string, skip, limit int,
) (entities.RoomsPage, error) {
	me, err := helpers.Oid(meHex)
	if err != nil {
		return entities.RoomsPage{}, err
	}

	rooms, err := s.RoomRepo.SearchRoomsOfUserSorted(ctx, me, q, skip, limit)
	if err != nil {
		return entities.RoomsPage{}, err
	}

	items := make([]entities.RoomSummary, 0, len(rooms))
	for _, r := range rooms {
		// load participants (brief)
		users, _ := s.UserRepo.FindUsersByIDs(ctx, r.Participants)

		rs := mapRoomSummaryFromModel(&r, users, 0)
		// lấy unread của tôi (giữ đúng style hiện tại)
		rs.Unread = s.RoomRepo.GetUnread(ctx, r.ID, me)
		// nếu là DM → đổi tên hiển thị thành tên người kia
		rs.UpdateRoomName(meHex)

		items = append(items, rs)
	}

	hasMore := len(items) == limit
	next := strconv.Itoa(skip + len(items))
	return entities.RoomsPage{
		Items: items,
		Meta:  entities.PageMeta{HasMore: hasMore, Next: next},
	}, nil
}

func (s *RoomService) GetRoomDetail(
	ctx context.Context,
	meHex string,
	roomHex string,
) (entities.RoomDetail, error) {
	var out entities.RoomDetail

	meID, err := helpers.Oid(meHex)
	if err != nil {
		return out, err
	}
	roomID, err := helpers.Oid(roomHex)
	if err != nil {
		return out, err
	}

	// 1) room
	rm, err := s.RoomRepo.FindRoomByID(ctx, roomID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return out, ErrNotFound
		}
		return out, err
	}

	// 2) kiểm tra membership của tôi
	mem, err := s.UserRepo.FindMembershipOfUser(ctx, roomID, meID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return out, ErrForbidden
		}
		return out, err
	}

	// 3) load participants
	users, err := s.UserRepo.FindUsersByIDs(ctx, rm.Participants)
	if err != nil {
		return out, err
	}
	briefs := make([]entities.UserBrief, 0, len(users))
	for _, u := range users {
		briefs = append(briefs, entities.UserBrief{
			ID:     u.ID.Hex(),
			Name:   u.Username,
			Avatar: u.AvatarURL,
		})
	}

	// 4) map LastMessage
	var lm *entities.LastMessage
	if rm.LastMessage != nil {
		lm = &entities.LastMessage{
			ID: rm.LastMessage.ID.Hex(),
			Sender: entities.UserBrief{
				ID:     rm.LastMessage.SenderID.Hex(),
				Name:   rm.LastMessage.SenderName,
				Avatar: rm.LastMessage.SenderAvatar,
			},
			Snippet:   rm.LastMessage.Snippet,
			CreatedAt: rm.LastMessage.CreatedAt,
		}
	}

	out = entities.RoomDetail{
		ID:           rm.ID.Hex(),
		Type:         entities.RoomType(rm.Type),
		Name:         rm.Name,
		Participants: briefs,
		LastMessage:  lm,
		Me: entities.MembershipLite{
			Role:        entities.Role(mem.Role),
			LastReadSeq: mem.LastReadSeq,
			LastReadAt:  mem.LastReadAt,
			Unread:      mem.Unread,
		},
		CreatedAt: rm.CreatedAt,
		UpdatedAt: rm.UpdatedAt,
	}

	// 5) nếu là DM => đổi tên hiển thị = tên người còn lại
	out.UpdateRoomNameForDM(meHex)

	return out, nil
}

func (s *RoomService) SetReadOrUnread(ctx context.Context, meHex string, roomHex string, isUnread bool) (entities.RoomDetail, error) {
	var out entities.RoomDetail

	meID, err := helpers.Oid(meHex)
	if err != nil {
		return out, err
	}
	roomID, err := helpers.Oid(roomHex)
	if err != nil {
		return out, err
	}

	// 1) kiểm tra membership của tôi
	mem, err := s.UserRepo.FindMembershipOfUser(ctx, roomID, meID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return out, ErrForbidden
		}
		return out, err
	}

	unread, err := s.RoomRepo.SetReadOrUnread(ctx, roomID, meID, isUnread)
	if err != nil {
		return out, err
	}

	out = entities.RoomDetail{
		Me: entities.MembershipLite{
			Role:        entities.Role(mem.Role),
			LastReadSeq: mem.LastReadSeq,
			LastReadAt:  mem.LastReadAt,
			Unread:      unread,
		},
	}

	// 5) nếu là DM => đổi tên hiển thị = tên người còn lại
	out.UpdateRoomNameForDM(meHex)

	return out, nil
}
