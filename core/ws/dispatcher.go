package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func dispatch(ctx context.Context, c *Client, raw []byte) {
	var e Envelope
	if err := json.Unmarshal(raw, &e); err != nil {
		return
	}
	log.Println("e.Type:", e.Type)

	if h, ok := GetHandler(e.Type); ok {
		h(ctx, c, e)
		return
	}

	// Fallback control
	if e.Type == Ping {
		_ = c.conn.WriteControl(websocket.PongMessage, nil, time.Now().Add(c.cfg.WriteWait))
	}
}
