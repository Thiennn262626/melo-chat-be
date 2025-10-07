package services

import (
	"context"
	"errors"
	"log"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/helpers"
	"melo-chat-be/core/models"
	"melo-chat-be/core/utils"
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RoomService struct {
	Repo  *repositories.ChatRepository
	Redis *utils.R
}

func NewRoomService(repo *repositories.ChatRepository, redis *utils.R) *RoomService {
	return &RoomService{Repo: repo, Redis: redis}
}

func (s *RoomService) FindDMRoom(ctx context.Context, me, other primitive.ObjectID) (entities.RoomSummary, int64, error) {
	dmKey := helpers.DMKeyOf(me, other)
	r, err := s.Repo.FindDMRoomByKey(ctx, dmKey)
	if err != nil {
		return entities.RoomSummary{}, 0, err
	}

	// lấy participants -> brief
	users, _ := s.Repo.FindUsersByIDs(ctx, r.Participants)
	rs := mapRoomSummaryFromModel(r, users, 0)

	// unread của tôi
	unread := s.Repo.GetUnread(ctx, r.ID, me) // repo nhỏ bổ sung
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
		if exist, _ := (*s.Repo).FindDMRoomByKey(ctx, dmKey); exist != nil {
			// Map ra RoomSummary từ room có sẵn
			users, _ := (*s.Repo).FindUsersByIDs(ctx, pids)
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
	created, err := (*s.Repo).CreateRoom(ctx, room)
	if err != nil {
		return out, err
	}

	// 4) Tạo memberships cho các participant (Unread=0, LastReadSeq=0)
	// TODO: nếu repo bạn quản membership riêng, tạo tại đây
	memberCount, err := (*s.Repo).InitMemberships(ctx, created.ID, pids)
	if err != nil {
		return out, err
	}
	if memberCount != len(pids) {
		return out, errors.New("failed init members")
	}
	// 5) Map sang DTO
	users, _ := (*s.Repo).FindUsersByIDs(ctx, pids)
	out = mapRoomSummaryFromModel(created, users, 0)
	return out, nil
}

func (s *RoomService) ListRoomsOfUser(ctx context.Context, meHex string, skip, limit int) (entities.RoomsPage, error) {
	me, err := helpers.Oid(meHex)
	if err != nil {
		return entities.RoomsPage{}, err
	}

	// // 1) lấy roomIds từ memberships của tôi
	// roomIDs, err := s.Repo.ListRoomIDsOfUser(ctx, me, skip, limit) // repo aggregate hoặc 2 bước
	// if err != nil {
	// 	return entities.RoomsPage{}, err
	// }

	// // 2) lấy rooms theo ids, sort updatedAt desc
	// rooms, err := s.Repo.FindRoomsByIDsSorted(ctx, roomIDs)
	// if err != nil {
	// 	return entities.RoomsPage{}, err
	// }

	rooms, err := s.Repo.ListRoomsOfUserSorted(ctx, me, skip, limit)
	if err != nil {
		return entities.RoomsPage{}, err
	}

	// 3) load participants, unread của tôi rồi map
	items := make([]entities.RoomSummary, 0, len(rooms))
	for _, r := range rooms {
		users, _ := s.Repo.FindUsersByIDs(ctx, r.Participants)
		rs := mapRoomSummaryFromModel(&r, users, 0)
		rs.Unread = s.Repo.GetUnread(ctx, r.ID, me)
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
