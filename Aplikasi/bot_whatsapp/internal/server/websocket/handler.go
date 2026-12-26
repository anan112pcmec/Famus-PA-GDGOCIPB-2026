package websocket

import (
	"context"
	"encoding/json"
	"log"

	"github.com/gofiber/contrib/websocket"
)

func (w *Websocket) forwardRequest(ctx context.Context, c *websocket.Conn, mt int, msg []byte) {
	var req WsFromUserRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		log.Println("invalid websocket payload:", err)
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"error":"INVALID_JSON"}`))
		return
	}

	switch req.Action {

	case ActionCheckStatus:
		// 2. Cek status sesi (try-session) saat dashboard dibuka / di-refresh
		w.actionCheckStatus(&req, c)
		log.Printf("[CHECK_STATUS] payload=%s", string(req.Payload))

	case ActionUnpairing:
		// 3. Lepas tautan nomor WhatsApp & bersihkan sesi bot
		w.actionUnpairing(&req, c)
		log.Printf("[UNPAIRING] payload=%s", string(req.Payload))
	case ActionPairing:
		w.actionPairing(&req, c)
		log.Printf("[UNPAIRING] payload=%s", string(req.Payload))
	case ActionSendMessage:
		// 4. Kirim persetujuan, penolakan, atau balasan Human-in-the-Loop
		w.actionSendMessage(&req, c)
		log.Printf("[SEND_MESSAGE] payload=%s", string(req.Payload))

	default:
		log.Printf("unknown action: %s (mt=%d)", req.Action, mt)
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"error":"UNKNOWN_ACTION"}`))
	}
}
