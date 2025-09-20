package utils

import (
	"encoding/json"
	"melo-chat-be/core/ws/models"

	"github.com/gorilla/websocket"
)

type Sender struct{}

var SenderInstance = &Sender{}

func (c *Sender) SendWSError(conn *websocket.Conn, messageError string) {
	errData, _ := json.Marshal(models.ErrorMessage{Message: messageError})
	conn.WriteJSON(models.WSMessage{
		Type:    "error",
		Payload: errData,
	})
}

func (c *Sender) SendWSResponse(conn *websocket.Conn, types, message string) {
	messageData, _ := json.Marshal(models.ErrorMessage{Message: message})
	conn.WriteJSON(models.WSMessage{
		Type:    types,
		Payload: messageData,
	})
}

func (c *Sender) SendWSAuthWarning(conn *websocket.Conn, messageError string) {
	errData, _ := json.Marshal(models.ErrorMessage{Message: messageError})
	conn.WriteJSON(models.WSMessage{
		Type:    "token_warning",
		Payload: errData,
	})
}

func (c *Sender) SendWSAuthDisconnect(conn *websocket.Conn, messageError string) {
	errData, _ := json.Marshal(models.ErrorMessage{Message: messageError})
	conn.WriteJSON(models.WSMessage{
		Type:    "force_disconnect",
		Payload: errData,
	})
}
