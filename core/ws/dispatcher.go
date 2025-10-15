package ws

import (
	"context"
	"encoding/json"
	"log"
	"melo-chat-be/core/entities"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

func dispatch(ctx context.Context, c *Client, raw []byte) {
	var e Envelope
	if err := json.Unmarshal(raw, &e); err != nil {
		return
	}

	log.Println("e.Type: ", e.Type)
	switch e.Type {
	case "ping":
		// Trả pong (control frame)
		_ = c.conn.WriteControl(websocket.PongMessage, nil, timeNowAdd(c.cfg.WriteWait))
		return

	case "user:join":
		// Không auth nên chỉ ack nhẹ
		c.send <- mustJSON(Envelope{Type: "user:ok"})
		return

	case "room:join":
		var p RoomPayload
		_ = json.Unmarshal(e.Data, &p)
		if p.RoomID == "" {
			return
		}
		c.hub.Join(c, p.RoomID)
		c.send <- mustJSON(Envelope{Type: "room:ok", Data: e.Data})
		// (tuỳ chọn) load lịch sử bằng WSService nếu controller cung cấp

	case "room:leave":
		var p RoomPayload
		_ = json.Unmarshal(e.Data, &p)
		if p.RoomID == "" {
			return
		}
		c.hub.Leave(c, p.RoomID)
		c.send <- mustJSON(Envelope{Type: "room:left", Data: e.Data})

	case "chat:send":
		var m entities.SendMessageRequest
		if err := json.Unmarshal(e.Data, &m); err != nil {
			return
		}
		if m.RoomID == "" || strings.TrimSpace(m.Text) == "" {
			return
		}
		// 1) Lưu DB + cập nhật unread/lastMessage (qua service)
		if c.hub.WSService != nil {
			members, err := c.hub.WSService.SaveMessageAndGetIDsMembers(ctx, c.userID, m)
			if err != nil {
				return
			}
			log.Println("members: ", members)
			// 2) Gửi full message cho những ai ĐANG ở room
			c.hub.broadcast <- RoomMessage{
				RoomID: m.RoomID,
				Data:   mustJSON(Envelope{Type: "chat:receive", Data: mustJSON(m)}),
			}

			log.Println("broadcast ")
			// 3) Notify nhẹ cho các thành viên khác KHÔNG ở room
			//    (client đang ở room sẽ nhận chat:receive rồi, không cần notify nữa)
			notifyFrame := mustJSON(Envelope{
				Type: "room:notify",
				Data: mustJSON(map[string]any{
					"roomId":    m.RoomID,
					"snippet":   snippetFrom(m.Text), // "[file]" hoặc cắt text
					"unreadInc": 1,
					// "ts":        m.Timestamp,
				}),
			})

			for _, uid := range members {
				// Nếu muốn tránh gửi double cho người đang ở room, có thể kiểm tra:
				if !c.hub.ClientInRoom(uid, m.RoomID) {

					log.Println("SendToUser: ", uid)
					c.hub.SendToUser(uid, notifyFrame)
				}
			}
		}

	default:
		// không biết
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func timeNowAdd(dur time.Duration) time.Time { return time.Now().Add(dur) }

func snippetFrom(text string) string {
	r := []rune(text) // chuyển string về mảng rune (rune là )
	n := len(r)
	if n > 50 {
		return text[0:50]
	}
	return text
}
