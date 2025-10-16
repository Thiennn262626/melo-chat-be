package ws_handlers

import (
	"context"
	"melo-chat-be/core/ws"
	"time"

	"github.com/gorilla/websocket"
)

func handlePing(ctx context.Context, c *ws.Client, e ws.Envelope) {
	_ = c.Conn().WriteControl(websocket.PongMessage, nil, time.Now().Add(c.Cfg().WriteWait))
}
