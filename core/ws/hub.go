package ws

import (
	"log"
	"sync"
)

// ===== Hub =====
type Hub struct {
	// Unicast theo user
	clientsByUser map[string]map[*Client]struct{}

	// Broadcast theo room
	rooms map[string]map[*Client]struct{}

	register   chan *Client
	unregister chan *Client
	broadcast  chan RoomMessage

	WSService WSServiceInterface
	Mutex     sync.RWMutex // Khóa chung cho cả hai map
}

type RoomMessage struct {
	RoomID string
	Data   []byte // raw JSON frame
}

func NewHub(svc WSServiceInterface) *Hub {
	return &Hub{
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		broadcast:     make(chan RoomMessage, 1024),
		clientsByUser: make(map[string]map[*Client]struct{}),
		rooms:         make(map[string]map[*Client]struct{}),
		WSService:     svc,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.Register(c)

		case c := <-h.unregister:
			h.Unregister(c)

		case msg := <-h.broadcast:
			// Chỉ broadcast tới room đích thay vì toàn cục
			h.BroadcastToRoom(msg.RoomID, msg.Data)
		}
	}
}

// ===== Room membership =====

func (h *Hub) Join(c *Client, roomID string) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	// tạo set room nếu chưa có
	if _, ok := h.rooms[roomID]; !ok {
		h.rooms[roomID] = make(map[*Client]struct{})
	}
	h.rooms[roomID][c] = struct{}{}

	// đánh dấu phòng tại client
	if c.rooms == nil {
		c.rooms = make(map[string]struct{})
	}
	c.rooms[roomID] = struct{}{}

	log.Printf("Client of user %s joined room %s. Room size: %d", c.userID, roomID, len(h.rooms[roomID]))
}

func (h *Hub) Leave(c *Client, roomID string) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	if members, ok := h.rooms[roomID]; ok {
		if _, has := members[c]; has {
			delete(members, c)
			// nếu room trống thì xóa
			if len(members) == 0 {
				delete(h.rooms, roomID)
			}
		}
	}

	if c.rooms != nil {
		delete(c.rooms, roomID)
	}

	log.Printf("Client of user %s left room %s.", c.userID, roomID)
}

// Kiểm tra: có bất kỳ phiên nào của userID đang ở roomID?
func (h *Hub) ClientInRoom(userID, roomID string) bool {
	h.Mutex.RLock()
	defer h.Mutex.RUnlock()

	members, ok := h.rooms[roomID]
	if !ok || len(members) == 0 {
		return false
	}
	for c := range members {
		if c.userID == userID {
			return true
		}
	}
	return false
}

// ===== Register / Unregister =====

func (h *Hub) Register(client *Client) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	if _, ok := h.clientsByUser[client.userID]; !ok {
		h.clientsByUser[client.userID] = make(map[*Client]struct{})
	}
	h.clientsByUser[client.userID][client] = struct{}{}

	log.Printf("User %s connected. Total connections: %d",
		client.userID, len(h.clientsByUser[client.userID]))
}

func (h *Hub) Unregister(client *Client) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	// Bỏ khỏi clientsByUser
	if set, ok := h.clientsByUser[client.userID]; ok {
		if _, exists := set[client]; exists {
			delete(set, client)
			if len(set) == 0 {
				delete(h.clientsByUser, client.userID)
			}
		}
	}

	// Bỏ khỏi tất cả room mà client đang ở
	for roomID := range client.rooms {
		if members, ok := h.rooms[roomID]; ok {
			delete(members, client)
			if len(members) == 0 {
				delete(h.rooms, roomID)
			}
		}
	}
	// đóng kênh send để goroutine writer của client thoát
	close(client.send)

	log.Printf("User %s disconnected. Remaining connections: %d",
		client.userID, len(h.clientsByUser[client.userID]))
}

// Gửi tới tất cả phiên của một user
func (h *Hub) SendToUser(userID string, message []byte) {
	stuck := make([]*Client, 0, 2)

	h.Mutex.RLock()
	if set, ok := h.clientsByUser[userID]; ok {
		for client := range set {
			select {
			case client.send <- message:
			default:
				stuck = append(stuck, client)
			}
		}
	}
	h.Mutex.RUnlock()

	for _, c := range stuck {
		log.Printf("Error sending to user %s. Disconnecting.", userID)
		h.Unregister(c)
	}
}

// Broadcast tới room cụ thể
func (h *Hub) BroadcastToRoom(roomID string, message []byte) {
	stuck := make([]*Client, 0, 4)

	h.Mutex.RLock()
	members, ok := h.rooms[roomID]
	if ok {
		for client := range members {
			select {
			case client.send <- message:
			default:
				stuck = append(stuck, client)
			}
		}
	}
	h.Mutex.RUnlock()

	for _, c := range stuck {
		log.Printf("Send blocked in room %s: disconnecting user %s", roomID, c.userID)
		h.Unregister(c)
	}
}

// ===== Broadcast =====

// Broadcast cho toàn bộ hệ thống (ít dùng). Nếu cần, gọi thẳng hàm này.
func (h *Hub) BroadcastAll(message []byte) {
	stuck := make([]*Client, 0, 8)

	h.Mutex.RLock()
	for _, set := range h.clientsByUser {
		for client := range set {
			select {
			case client.send <- message:
			default:
				// kênh tắc, thu thập để unregister sau khi nhả lock
				stuck = append(stuck, client)
			}
		}
	}
	h.Mutex.RUnlock()

	// Unregister ngoài lock để tránh deadlock
	for _, c := range stuck {
		log.Printf("Send blocked: disconnecting user %s", c.userID)
		h.Unregister(c)
	}
}
