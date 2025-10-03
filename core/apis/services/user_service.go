package services

import (
	"context"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/entities"
	mappers "melo-chat-be/core/mappings"
	"melo-chat-be/core/utils"
)

type UserService struct {
	Repo  *repositories.UserRepository
	Redis *utils.R
}

func NewUserService(repo *repositories.UserRepository, redis *utils.R) *UserService {
	return &UserService{Repo: repo, Redis: redis}
}
func (s *UserService) GetMyProfile(ctx context.Context, userID string) (*entities.User, error) {
	user, err := s.Repo.GetMyProfileByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return mappers.UserModelToEntity(user), nil
}
