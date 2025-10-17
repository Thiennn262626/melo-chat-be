package ws_handlers

import (
	"context"
	"encoding/json"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/ws"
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
		members, err := svc.SaveMessageAndGetIDsMembers(ctx, c.UserID(), m)
		if err != nil {
			c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.ChatErr, Data: ws.MustJSON(err.Error())}))
			return
		}

		c.Hub().BroadcastToRoom(m.RoomID, ws.MustJSON(ws.Envelope{Type: ws.ChatReceive, Data: ws.MustJSON(m)}))

		notify := ws.MustJSON(ws.Envelope{
			Type: ws.RoomNotify,
			Data: ws.MustJSON(map[string]any{
				"roomId":    m.RoomID,
				"snippet":   snippet(m.Text),
				"unreadInc": 1,
			}),
		})
		for _, uid := range members {
			if !c.Hub().ClientInRoom(uid, m.RoomID) {
				c.Hub().SendToUser(uid, notify)
			}
		}
		return
	}

	// fallback (chưa có service)
	c.Hub().BroadcastToRoom(m.RoomID, ws.MustJSON(ws.Envelope{Type: ws.ChatReceive, Data: ws.MustJSON(m)}))
}
