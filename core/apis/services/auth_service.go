package services

import (
	"context"
	"errors"
	"melo-chat-be/core/apis/repositories"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/models"
	"melo-chat-be/core/utils"
)

type AuthService struct {
	Repo *repositories.AuthRepository
}

type RegisterRequest struct {
	Email    string
	Password string
	Username string
	DOB      string
	Gender   string
}

type LoginRequest struct {
	Email    string
	Password string
}

func (s *AuthService) Register(ctx context.Context, req RegisterRequest) (*entities.User, error) {
	exists, _ := s.Repo.FindByEmail(ctx, req.Email)
	if exists != nil {
		return nil, errors.New("email already registered")
	}
	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.UserModel{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashed,
		Gender:       req.Gender,
		DOB:          req.DOB,
		Bio:          "Chưa cập nhật",
		AvatarURL:    "",
		Status:       "offline",
	}

	err = s.Repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return &entities.User{
		Username: user.Username,
		Email:    user.Email,
		Gender:   user.Gender,
		Bio:      user.Bio,
		Avatar:   user.AvatarURL,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*string, error) {
	account_info, err := s.Repo.FindAccountByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if !utils.CheckPasswordHash(req.Password, account_info.PasswordHash) {
		return nil, err
	}

	token, err := utils.JWT.GenerateAccessToken(account_info.ID)
	if err != nil {
		return nil, err
	}
	return &token, nil
}
