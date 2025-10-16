package ws

import "context"

type WSHandler func(ctx context.Context, c *Client, e Envelope)

var registry = map[EventType]WSHandler{}

func RegisterHandler(t EventType, h WSHandler) {
	registry[t] = h
}

func GetHandler(t EventType) (WSHandler, bool) {
	h, ok := registry[t]
	return h, ok
}
