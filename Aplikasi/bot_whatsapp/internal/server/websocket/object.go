// Package enums = enum pesan WebSocket (web-dashboard <-> bot) dan status sesi.
package websocket

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

// ClientAction = aksi dari web-dashboard ke bot.
type ClientAction string

const (
	ActionPairing     ClientAction = "PAIRING"
	ActionCheckStatus ClientAction = "CHECK_STATUS"
	ActionUnpairing   ClientAction = "UNPAIRING"
	ActionSendMessage ClientAction = "SEND_MESSAGE"
)

type WsFromUserRequest struct {
	Action     ClientAction     `json:"action"`
	Credential *pg_models.Users `json:"credential"`
	Payload    json.RawMessage  `json:"payload"`
}

func (w *WsFromUserRequest) Validating(ctx context.Context) int {
	d, s := w.Credential.Get(ctx)
	if s != http.StatusOK {
		return http.StatusUnauthorized
	}

	if len(d) == 0 || d[0].ID == uuid.Nil {
		return http.StatusNotFound
	}

	return http.StatusOK
}
