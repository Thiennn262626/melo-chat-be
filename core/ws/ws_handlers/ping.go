package ws_handlers

import (
	"context"
	"melo-chat-be/core/ws"
)

func handlePing(ctx context.Context, c *ws.Client, e ws.Envelope) {
	c.SendRaw(ws.MustJSON(ws.Envelope{Type: ws.Pong}))
}
