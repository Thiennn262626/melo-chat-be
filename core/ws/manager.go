package ws

import (
	"log"
	"melo-chat-be/core/ws/models"
	"sort"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Connection struct {
	Conn            *websocket.Conn
	UserID          string
	SessionID       string
	ConnID          string
	AccessTokenExp  time.Time
	WarnedToken     bool
	IsAuthenticated bool
}

type Manager struct {
	clientsMap    map[string]*Connection
	clientsSorted []*Connection // Được sắp theo thời gian hết hạn
	mu            sync.RWMutex
}

var WsManager = &Manager{
	clientsMap:    make(map[string]*Connection),
	clientsSorted: []*Connection{},
}

// func NewManager() *Manager {
// 	return &Manager{
// 		clientsMap:    make(map[string]*Connection),
// 		clientsSorted: []*Connection{},
// 	}
// }

func (m *Manager) Register(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if conn.UserID == "" {
		log.Println("[Register] ⚠️ UserID rỗng, không thể đăng ký kết nối.")
		return
	}

	m.clientsMap[conn.UserID] = conn
	log.Printf("[Register] ✅ User %s đã kết nối. ConnID: %s\n", conn.UserID, conn.ConnID)
	// Thêm conn vào đúng vị trí trong clientsSorted
	index := sort.Search(len(m.clientsSorted), func(i int) bool {
		return m.clientsSorted[i].AccessTokenExp.After(conn.AccessTokenExp)
	})
	m.clientsSorted = append(m.clientsSorted, nil)
	copy(m.clientsSorted[index+1:], m.clientsSorted[index:])
	m.clientsSorted[index] = conn
}

// Hủy đăng ký và đóng connection
func (m *Manager) Unregister(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.clientsMap, conn.UserID)

	for i, c := range m.clientsSorted {
		if c == conn {
			m.clientsSorted = append(m.clientsSorted[:i], m.clientsSorted[i+1:]...)
			break
		}
	}
	conn.Conn.Close()
}

func (m *Manager) GetConn(userID string) *Connection {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, ok := m.clientsMap[userID]
	if !ok {
		log.Printf("[GetConn] ❌ Không tìm thấy kết nối cho userID: %s\n", userID)
		return nil
	}

	return conn
}

// Gửi tin nhắn cho 1 user
func (m *Manager) SendToUser(toUserID string, msg models.WSMessage) {
	conn := m.GetConn(toUserID)
	if conn == nil {
		log.Printf("[WS] Người dùng %s không online", toUserID)
		return
	}
	err := conn.Conn.WriteJSON(msg)
	if err != nil {
		log.Printf("[WS] Lỗi khi gửi tin nhắn đến %s: %v", toUserID, err)
	}
}

// Chạy vòng kiểm tra token hết hạn
func (m *Manager) StartTokenMonitor() {
	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for range ticker.C {
			now := time.Now()
			m.mu.Lock()

			for i := 0; i < len(m.clientsSorted); i++ {
				conn := m.clientsSorted[i]
				remaining := conn.AccessTokenExp.Sub(now)
				log.Println("userID: ", conn.UserID+" - remaining: "+remaining.String())
				if remaining <= 0 {
					log.Println("[WS] Token hết hạn, đóng kết nối của user:", conn.UserID)
					_ = conn.Conn.WriteJSON(models.WSMessage{
						Type: "force_disconnect",
						Data: []byte(`{"message":"Token hết hạn. Vui lòng đăng nhập lại."}`),
					})
					m.Unregister(conn)
					i-- // Vì đã xóa phần tử tại vị trí i
					continue
				}

				if remaining < 30*time.Second && !conn.WarnedToken {
					_ = conn.Conn.WriteJSON(models.WSMessage{
						Type: "token_warning",
						Data: []byte(`{"message":"Token sắp hết hạn. Làm mới token!"}`),
					})
					conn.WarnedToken = true
				}

				if remaining >= 30*time.Second {
					break // Các conn còn lại đều còn lâu mới hết hạn
				}
			}
			m.mu.Unlock()
		}
	}()
}
