package mappers

import (
	"melo-chat-be/core/entities"
	"melo-chat-be/core/models"
)

func UserModelToEntity(m *models.UserModel) *entities.User {
	return &entities.User{
		ID:        m.ID.Hex(),
		Name:      m.Username,
		Email:     m.Email,
		Avatar:    m.AvatarURL,
		Gender:    m.Gender,
		Bio:       m.Bio,
		DOB:       m.DOB.Format("2006-01-02"),
		Status:    m.Status,
		LastLogin: m.LastLogin.Format("2006-01-02 15:04:05"),
	}
}
