package ws

import (
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

type Connection struct {
	Conn      *websocket.Conn
	UserID    string
	SessionID string
	ConnID    string
}

type Manager struct {
	clients map[string]*Connection
	mu      sync.RWMutex
}

var WsManager = &Manager{
	clients: make(map[string]*Connection),
}

func (m *Manager) GetConn(userID string) *Connection {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, ok := m.clients[userID]
	if !ok {
		log.Printf("[GetConn] ❌ Không tìm thấy kết nối cho userID: %s\n", userID)
		return nil
	}
	return conn
}

func (m *Manager) Register(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if conn.UserID == "" {
		log.Println("[Register] ⚠️ UserID rỗng, không thể đăng ký kết nối.")
		return
	}

	m.clients[conn.UserID] = conn
	log.Printf("[Register] ✅ User %s đã kết nối. ConnID: %s\n", conn.UserID, conn.ConnID)
}
