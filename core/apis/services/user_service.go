package services

import (
	"context"
	"errors"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/entities"
)

type UserService struct {
	Repo *repositories.UserRepository
}

func (s *UserService) GetMyProfile(ctx context.Context, email string) (*entities.User, error) {
	user, err := s.Repo.GetMyProfile(ctx, email)
	if err != nil {
		return nil, errors.New("Không tìm thấy User")
	}
	return user, nil
}
