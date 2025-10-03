package ws

type Hub struct {
	register   chan *Client
	unregister chan *Client
	broadcast  chan RoomMessage
	// users      map[string]map[*Client]struct{}
	clients map[*Client]struct{}
	rooms   map[string]map[*Client]struct{}
}

type RoomMessage struct {
	RoomID string
	Data   []byte // raw JSON frame
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan RoomMessage, 1024),
		clients:    make(map[*Client]struct{}),
		rooms:      make(map[string]map[*Client]struct{}),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = struct{}{}
		case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				for room := range c.rooms {
					if set, ok := h.rooms[room]; ok {
						delete(set, c)
						if len(set) == 0 {
							delete(h.rooms, room)
						}
					}
				}
				close(c.send)
			}
		case m := <-h.broadcast:
			if set, ok := h.rooms[m.RoomID]; ok {
				for cli := range set {
					select {
					case cli.send <- m.Data:
					default:
						// client chậm → đóng để bảo vệ server
						close(cli.send)
						delete(set, cli)
						delete(h.clients, cli)
					}
				}
			}
		}
	}
}

func (h *Hub) Join(c *Client, roomID string) {
	if _, ok := h.rooms[roomID]; !ok {
		h.rooms[roomID] = make(map[*Client]struct{})
	}
	h.rooms[roomID][c] = struct{}{}
	c.rooms[roomID] = struct{}{}
}

func (h *Hub) Leave(c *Client, roomID string) {
	if set, ok := h.rooms[roomID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.rooms, roomID)
		}
	}
	delete(c.rooms, roomID)
}

// // Hub.users: map[userID]map[*Client]struct{}
// func (h *Hub) SendToUser(userID string, data []byte) {
// 	if set, ok := h.users[userID]; ok {
// 		for cli := range set {
// 			select {
// 			case cli.send <- data:
// 			default:
// 				close(cli.send)
// 				delete(set, cli)
// 				delete(h.clients, cli)
// 			}
// 		}
// 	}
// }
