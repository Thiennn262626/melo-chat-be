package ws

import (
	"encoding/json"
	"melo-chat-be/core/entities"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

func dispatch(c *Client, raw []byte) {
	var e Envelope
	if err := json.Unmarshal(raw, &e); err != nil {
		return
	}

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
		_ = json.Unmarshal(e.Payload, &p)
		if p.RoomID == "" {
			return
		}
		c.hub.Join(c, p.RoomID)
		c.send <- mustJSON(Envelope{Type: "room:ok", Payload: e.Payload})
		// (tuỳ chọn) load lịch sử bằng WSService nếu controller cung cấp

	case "room:leave":
		var p RoomPayload
		_ = json.Unmarshal(e.Payload, &p)
		if p.RoomID == "" {
			return
		}
		c.hub.Leave(c, p.RoomID)
		c.send <- mustJSON(Envelope{Type: "room:left", Payload: e.Payload})

	case "chat:send":
		var m entities.SendMessageRequest
		if err := json.Unmarshal(e.Payload, &m); err != nil {
			return
		}
		if m.RoomID == "" || strings.TrimSpace(m.Text) == "" {
			return
		}

		// // 1) Lưu DB + cập nhật unread/lastMessage (qua service)
		// var members []string // danh sách userId là member room (ngoại trừ sender)
		// if c.svc != nil {
		// 	members, _ := c.svc.SaveMessage(m) // bạn implement: trả list memberId
		// }

		// // 2) Gửi full message cho những ai ĐANG ở room
		// c.hub.broadcast <- RoomMessage{
		// 	RoomID: m.ConversationID,
		// 	Data:   mustJSON(Envelope{Type: "chat:receive", Payload: mustJSON(m)}),
		// }

		// // 3) Notify nhẹ cho các thành viên khác KHÔNG ở room
		// //    (client đang ở room sẽ nhận chat:receive rồi, không cần notify nữa)
		// notifyFrame := mustJSON(Envelope{
		// 	Type: "room:notify",
		// 	Payload: mustJSON(map[string]any{
		// 		"roomId":    m.ConversationID,
		// 		"snippet":   snippetFrom(m), // "[file]" hoặc cắt text
		// 		"unreadInc": 1,
		// 		"ts":        m.Timestamp,
		// 	}),
		// })

		// for _, uid := range members {
		// 	// Nếu muốn tránh gửi double cho người đang ở room, có thể kiểm tra:
		// 	// if !c.hub.ClientInRoom(uid, m.ConversationID) { ... }
		// 	c.hub.SendToUser(uid, notifyFrame)
		// }

	default:
		// không biết
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func timeNowAdd(dur time.Duration) time.Time { return time.Now().Add(dur) }
