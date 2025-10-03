package services

import (
	"context"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/helpers"
	"melo-chat-be/core/utils"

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
