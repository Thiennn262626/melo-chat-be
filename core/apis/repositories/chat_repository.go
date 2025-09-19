package repositories

import (
	"go.mongodb.org/mongo-driver/mongo"
)

type ChatRepository struct {
	db *mongo.Database
}

func NewChatRepository(db *mongo.Database) *ChatRepository {
	return &ChatRepository{db: db}
}
