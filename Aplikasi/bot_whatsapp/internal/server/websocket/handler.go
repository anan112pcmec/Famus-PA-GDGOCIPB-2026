package websocket

import (
	"context"
	"encoding/json"
	"log"

	"github.com/gofiber/contrib/websocket"
)

func (w *Websocket) forwardRequest(ctx context.Context, c *websocket.Conn, mt int, msg []byte) {
	if w == nil || c == nil {
		return
	}

	if mt != websocket.TextMessage {
		log.Printf("unsupported websocket message type: %d", mt)
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"error":"UNSUPPORTED_MESSAGE_TYPE"}`))
		return
	}

	var req WsFromUserRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		log.Println("invalid websocket payload:", err)
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"error":"INVALID_JSON"}`))
		return
	}

	switch req.Action {
	case ActionCheckStatus:
		// 2. Cek status sesi (try-session) saat dashboard dibuka / di-refresh
		status := w.actionCheckStatus(ctx, &req, c)
		log.Printf("[CHECK_STATUS] status=%d payload_len=%d", status, len(req.Payload))

	case ActionUnpairing:
		// 3. Lepas tautan nomor WhatsApp & bersihkan sesi bot
		status := w.actionUnpairing(ctx, &req, c)
		log.Printf("[UNPAIRING] status=%d payload_len=%d", status, len(req.Payload))

	case ActionPairing:
		status := w.actionPairing(ctx, &req, c)
		log.Printf("[PAIRING] status=%d payload_len=%d", status, len(req.Payload))

	case ActionSendMessage:
		// 4. Kirim persetujuan, penolakan, atau balasan Human-in-the-Loop
		status := w.actionSendMessage(ctx, &req, c)
		log.Printf("[SEND_MESSAGE] status=%d payload_len=%d", status, len(req.Payload))

	default:
		log.Printf("unknown action: %s (mt=%d)", req.Action, mt)
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"error":"UNKNOWN_ACTION"}`))
	}
}
