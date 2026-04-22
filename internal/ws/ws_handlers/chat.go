package ws_handlers

import (
	"context"
	"encoding/json"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/ws"
	"strings"
)

func handleChatSend(ctx context.Context, c *ws.Client, e ws.Envelope) {
	var m entities.SendMessageRequest
	if err := json.Unmarshal(e.Data, &m); err != nil {
		c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.ChatErr, Data: ws.MustJSON(err.Error())}))
		return
	}
	if m.RoomID == "" || strings.TrimSpace(m.Text) == "" {
		c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.ChatErr, Data: ws.MustJSON("roomId and text are required")}))
		return
	}
	if svc := c.Hub().WSService; svc != nil {
		result, err := svc.SaveMessageAndGetIDsMembers(ctx, c.UserID(), m)
		if err != nil {
			c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.ChatErr, Data: ws.MustJSON(err.Error())}))
			return
		}
		mess := result.Message
		base := ws.ChatBaseData{
			MessageID: mess.ID,
			RoomID:    mess.RoomID,
			CreatedAt: mess.CreatedAt,
		}
		ack := ws.ChatAckData{
			ChatBaseData: base,
			ClientTempId: mess.ClientTempId,
		}
		c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.ChatAck, Data: ws.MustJSON(ack)}))

		c.Hub().BroadcastToRoom(m.RoomID, ws.MustJSON(ws.Envelope{Type: ws.ChatReceive, Data: ws.MustJSON(ws.ChatReceiveData{
			ChatAckData: ack,
			Sender:      mess.Sender,
			Seq:         mess.Seq,
			Type:        string(mess.Type),
			Text:        mess.Text,
		})}))

		notify := ws.MustJSON(ws.Envelope{
			Type: ws.RoomNotify,
			Data: ws.MustJSON(ws.ChatRoomNotify{
				ChatBaseData: base,
				SenderID:     mess.Sender.ID,
				Seq:          mess.Seq,
				Snippet:      snippet(mess.Text),
				UnreadInc:    1,
			}),
		})
		for _, uid := range result.MemberIds {
			if !c.Hub().ClientInRoom(uid, m.RoomID) {
				c.Hub().SendToUser(uid, notify)
			}
		}
		return
	}

	// fallback (chưa có service)
	c.Hub().BroadcastToRoom(m.RoomID, ws.MustJSON(ws.Envelope{Type: ws.ChatReceive, Data: ws.MustJSON(m)}))
}
