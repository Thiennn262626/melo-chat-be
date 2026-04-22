package ws_handlers

import (
	"context"
	"encoding/json"
	"melo-chat-be/internal/ws"
)

func handleRoomJoin(ctx context.Context, c *ws.Client, e ws.Envelope) {
	var p ws.RoomPayload
	_ = json.Unmarshal(e.Data, &p)
	if p.RoomID == "" {
		c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.ErrorEvt, Data: ws.MustJSON(map[string]string{"message": "roomId is required"})}))
		return
	}
	c.Hub().Join(c, p.RoomID)
	c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.RoomOK, Data: e.Data}))
}

func handleRoomLeave(ctx context.Context, c *ws.Client, e ws.Envelope) {
	var p ws.RoomPayload
	_ = json.Unmarshal(e.Data, &p)
	if p.RoomID == "" {
		c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.ErrorEvt, Data: ws.MustJSON(map[string]string{"message": "roomId is required"})}))
		return
	}
	c.Hub().Leave(c, p.RoomID)
	c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.RoomLeft, Data: e.Data}))
}
