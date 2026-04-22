package ws_handlers

import "melo-chat-be/internal/ws"

// // Control
// Ping     EventType = "ping" ->
// Pong     EventType = "pong" <-
// Ready    EventType = "ready"
// ErrorEvt EventType = "error" <-

// // User/session
// UserJoin EventType = "user:join" ->
// UserOK   EventType = "user:ok" <-

// // Room
// RoomJoin   EventType = "room:join"
// RoomOK     EventType = "room:ok"
// RoomLeave  EventType = "room:leave"
// RoomLeft   EventType = "room:left"
// RoomNotify EventType = "room:notify"

// // Chat/messages
// ChatSend    EventType = "chat:send"
// ChatReceive EventType = "chat:receive"
// ChatErr     EventType = "chat:err"
func RegisterAll() {
	ws.RegisterHandler(ws.Ping, handlePing)

	ws.RegisterHandler(ws.UserJoin, handleUserJoin)

	ws.RegisterHandler(ws.RoomJoin, handleRoomJoin)
	ws.RegisterHandler(ws.RoomLeave, handleRoomLeave)

	ws.RegisterHandler(ws.ChatSend, handleChatSend)
}
