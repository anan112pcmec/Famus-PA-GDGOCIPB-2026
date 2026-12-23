// Package enums = enum pesan WebSocket (web-dashboard <-> bot) dan status sesi.
package websocket

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/storage"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

// ClientAction = aksi dari web-dashboard ke bot.
type ClientAction string

const (
	ActionHandshake   ClientAction = "HANDSHAKE"
	ActionPairing     ClientAction = "PAIRING"
	ActionCheckStatus ClientAction = "CHECK_STATUS"
	ActionUnpairing   ClientAction = "UNPAIRING"
	ActionSendMessage ClientAction = "SEND_MESSAGE"
)

type AppEvent string

const (
	EventCodePairing   AppEvent = "CODE_PAIRING"
	EventSessionStatus AppEvent = "SESSION_STATUS"
	EventUnpaired      AppEvent = "UNPAIRED"
	EventLLMCredential AppEvent = "LLM_CREDENTIAL"
	EventNRT           AppEvent = "NRT"
	EventSendFailed    AppEvent = "SEND_FAILED" // gagal kirim pesan seketika
	EventSendResult    AppEvent = "SEND_RESULT" // ack SEND_MESSAGE
)

type SessionStatus string

const (
	SessionPairing  SessionStatus = "PAIRING"
	SessionPaired   SessionStatus = "PAIRED"
	SessionCanceled SessionStatus = "CANCELED"
	SessionUnpaired SessionStatus = "UNPAIRED"
)

type WsFromUserRequest struct {
	Action     ClientAction    `json:"action"`
	Credential pg_models.Users `json:"credential"`
	Payload    json.RawMessage `json:"payload"`
}

func (w *WsFromUserRequest) Validating(ctx context.Context) int {
	d, s := w.Credential.Get(ctx)
	if s != http.StatusOK {
		return http.StatusUnauthorized
	}

	c, ok := storage.TranslateToMultipleContractFromAny(ctx, d)
	if !ok || c == nil {
		return http.StatusUnauthorized
	}

	users, err := storage.TranslateMultipleContract[pg_models.Users](ctx, *c, storage.Yes)
	if err != nil {
		return http.StatusUnauthorized
	}

	if len(users) == 0 || users[0].ID == uuid.Nil {
		return http.StatusNotFound
	}

	return http.StatusOK
}

type WsFromApplicationRequest struct {
	Event   AppEvent `json:"event"`
	Payload any      `json:"payload"`
}
