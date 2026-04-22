package ws

import (
	"context"
	"encoding/json"
	"log"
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
	c.SendRaw(MustJSON(Envelope{Type: ErrorEvt, Data: MustJSON(map[string]string{"message": "event not found"})}))
}
