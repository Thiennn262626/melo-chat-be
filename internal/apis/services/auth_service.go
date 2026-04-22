package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"melo-chat-be/internal/apis/repositories"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/helpers"
	"melo-chat-be/internal/models"
	"melo-chat-be/internal/utils"
	"strings"
	"time"
)

type AuthService struct {
	Repo  *repositories.AuthRepository
	Redis *utils.R
}

func NewAuthService(repo *repositories.AuthRepository, redis *utils.R) *AuthService {
	return &AuthService{Repo: repo, Redis: redis}
}

type RegisterRequest struct {
	Email    string  `json:"email" binding:"required,email"`
	Password string  `json:"password" binding:"required,min=8,max=72"`
	Username string  `json:"username" binding:"required,alphanumunicode,min=3,max=32"`
	DOB      *string `json:"dob" binding:"omitempty,datetime=2006-01-02"`
	Gender   string  `json:"gender" binding:"omitempty,oneof=male female transgender cisgender"`
}

func (r RegisterRequest) DOBTime() (*time.Time, error) {
	if r.DOB == nil || *r.DOB == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", *r.DOB) // UTC
	if err != nil {
		return nil, err
	}
	return &t, nil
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
	dob, err := req.DOBTime()
	if err != nil {
		return nil, err
	}
	user := &models.UserModel{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashed,
		Gender:       models.Gender(req.Gender),
		DOB:          dob,
		Bio:          "Chưa cập nhật",
		AvatarURL:    "",
		Status:       "offline",
		EmailNorm:    helpers.EmailNorm(req.Email),
		UsernameNorm: helpers.UsernameNorm(req.Username),
	}

	err = s.Repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return &entities.User{
		Name:   user.Username,
		Email:  user.Email,
		Gender: user.Gender,
		Bio:    user.Bio,
		Avatar: user.AvatarURL,
	}, nil
}

type SessionInfo struct {
	JTI       string    `json:"jti"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *AuthService) Login(ctx context.Context, req entities.LoginRequest) (string, string, error) {
	account_info, err := s.Repo.FindAccountByEmail(ctx, req.Email)
	if err != nil {
		return "", "", err
	}

	if !utils.CheckPasswordHash(req.Password, account_info.PasswordHash) {
		return "", "", errors.New("")
	}

	token, err := utils.JWT.GenerateAccessToken(account_info.ID.Hex())
	if err != nil {
		return "", "", err
	}
	refresh_token, err := utils.JWT.GenerateRefreshToken(account_info.ID.Hex())
	if err != nil {
		return "", "", err
	}
	//save session refresh token
	claims, err := utils.JWT.DecodeRefreshToken(refresh_token)
	if err != nil {
		return "", "", err
	}
	err = s.SaveSession(ctx, claims.Subject, claims.ID, "macbook", "192.168.1.16", claims.ExpiresAt.Time)

	if err != nil {
		log.Println(err)
		return "", "", err
	}
	return token, refresh_token, nil
}

func (s *AuthService) GetUserSessions(ctx context.Context, userID string) ([]SessionInfo, error) {
	pattern := fmt.Sprintf("session:%s:*", userID)
	keys, err := s.Redis.Keys(ctx, pattern)
	if err != nil {
		return nil, err
	}
	var sessions []SessionInfo
	for _, key := range keys {
		var si SessionInfo
		err := s.Redis.GetJSON(ctx, key, &si)
		if err == nil {
			sessions = append(sessions, si)
		}
	}
	return sessions, nil
}
func (s *AuthService) SaveSession(ctx context.Context, userID, jti, userAgent, ip string, exp time.Time) error {
	session := SessionInfo{
		JTI:       jti,
		UserAgent: userAgent,
		IP:        ip,
		IssuedAt:  time.Now(),
		ExpiresAt: exp,
	}

	key := fmt.Sprintf("session:%s:%s", userID, jti)
	ttl := time.Until(exp)
	return s.Redis.SetJSON(ctx, key, session, ttl) // custom helper lưu JSON
}

func (s *AuthService) RevokeSession(ctx context.Context, userID, jti string) error {
	key := fmt.Sprintf("session:%s:%s", userID, jti)

	// Get session info để tính TTL còn lại
	var session SessionInfo
	if err := s.Redis.GetJSON(ctx, key, &session); err != nil {
		return err
	}
	ttl := time.Until(session.ExpiresAt)

	// Thêm vào blacklist
	blacklistKey := fmt.Sprintf("blacklist:%s", jti)
	if err := s.Redis.Set(ctx, blacklistKey, "revoked", ttl); err != nil {
		return err
	}

	// Xóa khỏi danh sách session
	return s.Redis.Del(ctx, key)
}

func (s *AuthService) CheckEmailAvailable(ctx context.Context, email string) (bool, error) {
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return false, nil
	}
	exists, err := s.Repo.EmailExists(ctx, norm)
	if err != nil {
		return false, err
	}
	return !exists, nil
}
