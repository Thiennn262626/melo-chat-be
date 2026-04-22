package ws

import (
	"context"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID string
	cfg    Config
	rooms  map[string]struct{}
	// svc    *services.WSService
	ExpiresAt time.Time
}

func (c *Client) Hub() *Hub                  { return c.hub }
func (c *Client) Conn() *websocket.Conn      { return c.conn }
func (c *Client) Send() chan []byte          { return c.send }
func (c *Client) UserID() string             { return c.userID }
func (c *Client) Cfg() Config                { return c.cfg }
func (c *Client) Rooms() map[string]struct{} { return c.rooms }
func (c *Client) SendRaw(b []byte)           { c.send <- b }
func (c *Client) SendJSON(b []byte)          { c.SendRaw(b) }

func NewClient(h *Hub, userID string, conn *websocket.Conn, cfg Config, t time.Time) *Client {
	return &Client{
		hub:    h,
		userID: userID,
		conn:   conn,
		cfg:    cfg,
		// svc:   svc,
		send:      make(chan []byte, 256),
		rooms:     make(map[string]struct{}),
		ExpiresAt: t,
	}
}

func (c *Client) readPump(ctx context.Context) {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(c.cfg.ReadLimit)
	_ = c.conn.SetReadDeadline(time.Now().Add(c.cfg.PongWait))

	c.conn.SetPongHandler(func(string) error {
		if !c.ExpiresAt.IsZero() && time.Now().After(c.ExpiresAt) {
			_ = c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "token expired"))
			return nil
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(c.cfg.PongWait))
		return nil
	})

	for {
		msgType, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if msgType != websocket.TextMessage {
			continue
		}
		dispatch(ctx, c, raw)
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(c.cfg.PingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(c.cfg.WriteWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = w.Write(msg)
			_ = w.Close()
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(c.cfg.WriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
