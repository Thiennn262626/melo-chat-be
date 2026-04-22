package services

import (
	"context"
	"melo-chat-be/internal/apis/repositories"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/helpers"
	mappers "melo-chat-be/internal/mappings"
	"melo-chat-be/internal/utils"
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserService struct {
	RoomRepo *repositories.RoomRepository
	UserRepo *repositories.UserRepository
	Redis    *utils.R
}

func NewUserService(roomRepo *repositories.RoomRepository, userRepo *repositories.UserRepository, redis *utils.R) *UserService {
	return &UserService{RoomRepo: roomRepo, UserRepo: userRepo, Redis: redis}
}
func (s *UserService) GetMyProfile(ctx context.Context, userID string) (*entities.User, error) {
	user, err := s.UserRepo.GetMyProfileByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return mappers.UserModelToEntity(user), nil
}

func (s *UserService) SearchPeople(
	ctx context.Context, meHex, q string, skip, limit int,
) (entities.UserSearchPage, error) {
	var out entities.UserSearchPage
	me, err := helpers.Oid(meHex)
	if err != nil {
		return out, err
	}

	// 1) tìm user theo keyword, loại trừ chính tôi
	users, err := s.UserRepo.SearchUsersByKeyword(ctx, me, q, skip, limit)
	if err != nil {
		return out, err
	}
	if len(users) == 0 {
		return entities.UserSearchPage{Items: []entities.UserSearchItem{}, Meta: entities.PageMeta{HasMore: false}}, nil
	}

	// 2) map ids để tra DM room
	ids := make([]primitive.ObjectID, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}

	// 3) tìm các room DM giữa tôi và từng user (nếu có)
	// trả map[userID]roomID
	dmMap, _ := s.RoomRepo.FindDMRoomIDsForPairs(ctx, me, ids)

	// 4) map DTO
	items := make([]entities.UserSearchItem, 0, len(users))
	for _, u := range users {
		it := entities.UserSearchItem{
			User: entities.UserBrief{ID: u.ID.Hex(), Name: u.Username, Avatar: u.AvatarURL},
		}
		if rid, ok := dmMap[u.ID]; ok {
			it.DMRoomID = rid.Hex()
		}
		items = append(items, it)
	}
	hasMore := len(items) == limit
	out = entities.UserSearchPage{
		Items: items,
		Meta:  entities.PageMeta{HasMore: hasMore, Next: strconv.Itoa(skip + len(items))},
	}
	return out, nil
}
