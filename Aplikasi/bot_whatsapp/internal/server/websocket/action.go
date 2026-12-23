package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gofiber/contrib/websocket"

	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (w *Websocket) actionHandshake(r *WsFromUserRequest, c *websocket.Conn) int {
	if status := r.Validating(context.Background()); status != http.StatusOK {
		raw, _ := json.Marshal(WsFromApplicationRequest{Event: EventSessionStatus, Payload: "UNAUTHORIZED"})
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return status
	}

	userID := r.Credential.ID.String()
	log.Printf("[HANDSHAKE] user_id=%s", userID)
	raw, _ := json.Marshal(WsFromApplicationRequest{
		Event: EventSessionStatus,
		Payload: map[string]any{
			"user_id":       userID,
			"authenticated": true,
		},
	})
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionPairing(r *WsFromUserRequest, c *websocket.Conn) int {
	userID := r.Credential.ID.String()
	log.Printf("[PAIRING] user_id=%s", userID)

	// TODO: implement pairing logic

	raw, _ := json.Marshal(WsFromApplicationRequest{
		Event: EventCodePairing,
		Payload: map[string]any{
			"user_id": userID,
			"status":  SessionPairing,
		},
	})
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionCheckStatus(r *WsFromUserRequest, c *websocket.Conn) int {
	userID := r.Credential.ID.String()
	status := SessionUnpaired
	log.Printf("[CHECK_STATUS] user_id=%s status=%s", userID, status)

	// TODO: implement check status logic

	raw, _ := json.Marshal(WsFromApplicationRequest{
		Event: EventSessionStatus,
		Payload: map[string]any{
			"user_id": userID,
			"status":  status,
		},
	})
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionUnpairing(r *WsFromUserRequest, c *websocket.Conn) int {
	userID := r.Credential.ID.String()
	log.Printf("[UNPAIRING] user_id=%s", userID)

	// TODO: implement unpairing logic

	raw, _ := json.Marshal(WsFromApplicationRequest{
		Event: EventUnpaired,
		Payload: map[string]any{
			"user_id": userID,
			"status":  SessionUnpaired,
		},
	})
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionSendMessage(r *WsFromUserRequest, c *websocket.Conn) int {
	var p pg_models.ScheduledChat
	if err := json.Unmarshal(r.Payload, &p); err != nil {
		raw, _ := json.Marshal(WsFromApplicationRequest{Event: EventSendFailed, Payload: "INVALID_SEND_MESSAGE_PAYLOAD"})
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return http.StatusBadRequest
	}

	log.Printf("[SEND_MESSAGE] id=%s user_id=%s", p.ID, p.UserID)

	// TODO: implement send message logic

	raw, _ := json.Marshal(WsFromApplicationRequest{
		Event: EventSendResult,
		Payload: map[string]any{
			"id":      p.ID,
			"user_id": p.UserID,
			"sent":    true,
		},
	})
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}
