package services

import (
	"context"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/entities"
)

type UserService struct {
	Repo *repositories.UserRepository
}

func (s *UserService) GetMyProfile(ctx context.Context, userID string) (*entities.User, error) {
	user, err := s.Repo.GetMyProfileByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return user, nil
}
