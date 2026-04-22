package services

// import (
// 	"context"
// 	"errors"
// 	"log"
// 	"melo-chat-be/internal/apis/repositories"
// 	"melo-chat-be/internal/entities"
// 	"melo-chat-be/internal/helpers"
// 	"melo-chat-be/internal/models"
// 	"melo-chat-be/internal/utils"

// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// type MessageService struct {
// 	Repo  *repositories.ChatRepository
// 	Redis *utils.R
// }

// func NewMessageService(repo *repositories.ChatRepository, redis *utils.R) *MessageService {
// 	return &MessageService{Repo: repo, Redis: redis}
// }

// func (s *MessageService) CreateMessage(ctx context.Context, r entities.CreateMessageRequest) (entities.MessageSummary, error) {
// 	var out entities.MessageSummary

// 	if r.Type != entities.MessageDM && r.Type != entities.MessageGroup {
// 		return out, errors.New("invalid Message type")
// 	}
// 	if len(r.ParticipantIDs) < 2 {
// 		return out, errors.New("at least 2 participants")
// 	}

// 	// 1) Parse participant IDs
// 	pids := make([]primitive.ObjectID, 0, len(r.ParticipantIDs))
// 	for _, pid := range r.ParticipantIDs {
// 		oidv, err := helpers.Oid(pid)
// 		if err != nil {
// 			return out, err
// 		}
// 		pids = append(pids, oidv)
// 	}

// 	// 2) Nếu DM: check tồn tại theo dmKey
// 	var dmKey string
// 	if r.Type == entities.MessageDM {
// 		if len(pids) != 2 {
// 			return out, errors.New("dm requires exactly 2 participants")
// 		}
// 		dmKey = helpers.DMKeyOf(pids[0], pids[1])
// 		if exist, _ := (*s.Repo).FindDMMessageByKey(ctx, dmKey); exist != nil {
// 			// Map ra MessageSummary từ Message có sẵn
// 			users, _ := (*s.Repo).FindUsersByIDs(ctx, pids)
// 			out = mapMessageSummaryFromModel(exist, users, 0) // Unread sẽ set từ Membership trong controller/UC

// 			log.Println("exist Message: ", dmKey)
// 			return out, nil
// 		}
// 	}
// 	log.Println("Tạo Message mới")
// 	// 3) Tạo Message mới
// 	nowT := helpers.Now()
// 	Message := &models.MessageModel{
// 		Type:         models.MessageType(r.Type),
// 		Name:         r.Name,
// 		Participants: pids,
// 		DMKey:        dmKey,
// 		Seq:          0,
// 		UpdatedAt:    nowT,
// 		CreatedAt:    nowT,
// 	}
// 	created, err := (*s.Repo).CreateMessage(ctx, Message)
// 	if err != nil {
// 		return out, err
// 	}

// 	// 4) Tạo memberships cho các participant (Unread=0, LastReadSeq=0)
// 	// TODO: nếu repo bạn quản membership riêng, tạo tại đây
// 	memberCount, err := (*s.Repo).InitMemberships(ctx, created.ID, pids)
// 	if err != nil {
// 		return out, err
// 	}
// 	if memberCount != len(pids) {
// 		return out, errors.New("failed init members")
// 	}
// 	// 5) Map sang DTO
// 	users, _ := (*s.Repo).FindUsersByIDs(ctx, pids)
// 	out = mapMessageSummaryFromModel(created, users, 0)
// 	return out, nil
// }
