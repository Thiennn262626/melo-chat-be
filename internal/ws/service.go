package ws

import (
	"context"
	"melo-chat-be/internal/entities"
)

// WSService là interface bạn đã có ở services.NewWSService(chatRepo, rdb)
// Triển khai thật của bạn sẽ lưu DB/Redis...
type WSServiceInterface interface {
	SaveMessageAndGetIDsMembers(ctx context.Context, sender_id string, req entities.SendMessageRequest) (entities.MessageAndMemberIds, error)
}
