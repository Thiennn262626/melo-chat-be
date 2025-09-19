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
	now := time.Now()
	log.Println("[m.clientsSorted] trước khi thêm mới: ")
	for i, c := range m.clientsSorted {
		log.Printf("[m.clientsSorted[%d]: %s - %s]\n", i, c.UserID, c.AccessTokenExp.Sub(now))
	}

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

	log.Println("[m.clientsSorted] sau khi thêm mới: ")
	for i, c := range m.clientsSorted {
		log.Printf("[m.clientsSorted[%d]: %s - %s]\n", i, c.UserID, c.AccessTokenExp.Sub(now))
	}
}

// Hủy đăng ký và đóng connection
func (m *Manager) Unregister(conn *Connection) {
	// m.mu.Lock()
	// defer m.mu.Unlock()

	log.Println("Map list ban dau: ", len(m.clientsMap))
	delete(m.clientsMap, conn.UserID)
	log.Println("Map list sau khi xoa: ", len(m.clientsMap))
	for i, c := range m.clientsSorted {
		if c == conn {
			log.Println("sorted list ban dau: ", len(m.clientsSorted))
			m.clientsSorted = append(m.clientsSorted[:i], m.clientsSorted[i+1:]...)
			log.Println("sorted list sau khi xoa: ", len(m.clientsSorted))
			break
		}
	}
	conn.Conn.Close()
}

// func (m *Manager) UpdateSorted(conn *Connection) {
// 	m.mu.Lock()
// 	defer m.mu.Unlock()

// 	// Bước 1: Xóa conn hiện tại ra khỏi m.clientsSorted
// 	for i, c := range m.clientsSorted {
// 		if c == conn {
// 			m.clientsSorted = append(m.clientsSorted[:i], m.clientsSorted[i+1:]...)
// 			break
// 		}
// 	}

// 	// Bước 2: Tìm vị trí mới theo AccessTokenExp
// 	index := sort.Search(len(m.clientsSorted), func(i int) bool {
// 		return m.clientsSorted[i].AccessTokenExp.After(conn.AccessTokenExp)
// 	})

// 	// Bước 3: Chèn lại conn vào đúng vị trí
// 	m.clientsSorted = append(m.clientsSorted, nil)
// 	copy(m.clientsSorted[index+1:], m.clientsSorted[index:])
// 	m.clientsSorted[index] = conn
// }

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

// // Chạy vòng kiểm tra token hết hạn
// func (m *Manager) StartTokenMonitor() {
// 	ticker := time.NewTicker(10 * time.Second)
// 	go func() {
// 		for range ticker.C {
// 			now := time.Now()
// 			m.mu.Lock()
// 			log.Println("StartTokenMonitor sorted list: ", len(m.clientsSorted))
// 			for i := 0; i < len(m.clientsSorted); i++ {
// 				conn := m.clientsSorted[i]
// 				remaining := conn.AccessTokenExp.Sub(now)
// 				log.Println("userID: ", conn.UserID+" - remaining: "+remaining.String())
// 				log.Println("AccessTokenExp:", conn.AccessTokenExp.Format(time.RFC3339))

// 				if remaining <= 0 {
// 					log.Println("[WS] Token hết hạn, đóng kết nối của user:", conn.UserID)
// 					utils.SenderInstance.SendWSAuthDisconnect(conn.Conn, "Token hết hạn")

// 					log.Println("Unregister:", conn.UserID)
// 					m.Unregister(conn)
// 					i-- // Vì đã xóa phần tử tại vị trí i
// 					continue
// 				}

// 				// if remaining < 30*time.Second && !conn.WarnedToken {
// 				if remaining < 14*time.Minute {
// 					mess := fmt.Sprintf("Token hết hạn sau %s", remaining.String())
// 					utils.SenderInstance.SendWSAuthWarning(conn.Conn, mess)
// 					conn.WarnedToken = true
// 				}

// 				if remaining >= 30*time.Second {
// 					break // Các conn còn lại đều còn lâu mới hết hạn
// 				}
// 			}
// 			m.mu.Unlock()
// 		}
// 	}()
// }
