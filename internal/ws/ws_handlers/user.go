package ws_handlers

import (
	"context"
	"melo-chat-be/internal/ws"
)

func handleUserJoin(ctx context.Context, c *ws.Client, e ws.Envelope) {
	c.SendJSON(ws.MustJSON(ws.Envelope{Type: ws.UserOK, Data: ws.MustJSON(map[string]any{"userId": c.UserID()})}))
}
