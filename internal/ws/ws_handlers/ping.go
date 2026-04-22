package ws_handlers

import (
	"context"
	"melo-chat-be/internal/ws"
)

func handlePing(ctx context.Context, c *ws.Client, e ws.Envelope) {
	c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.Pong}))
}
