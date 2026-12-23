package websocket

import (
	"encoding/json"
	"log"

	"github.com/gofiber/contrib/websocket"
)

func (w *Websocket) forwardRequest(c *websocket.Conn, mt int, msg []byte) {
	var req WsFromUserRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		log.Println("invalid websocket payload:", err)
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"error":"INVALID_JSON"}`))
		return
	}

	switch req.Action {
	case ActionHandshake:
		// 1. Handshake & cek kredensial pengguna dari req.Payload
		log.Printf("[HANDSHAKE] payload=%s", string(req.Payload))

	case ActionPairing:
		// 2. Pairing nomor WhatsApp ke bot menggunakan user_id di req.Payload
		log.Printf("[PAIRING] payload=%s", string(req.Payload))

	case ActionCheckStatus:
		// 3. Cek status sesi (try-session) saat dashboard dibuka / di-refresh
		log.Printf("[CHECK_STATUS] payload=%s", string(req.Payload))

	case ActionUnpairing:
		// 4. Lepas tautan nomor WhatsApp & bersihkan sesi bot
		log.Printf("[UNPAIRING] payload=%s", string(req.Payload))

	case ActionSendMessage:
		// 5. Kirim persetujuan, penolakan, atau balasan Human-in-the-Loop
		log.Printf("[SEND_MESSAGE] payload=%s", string(req.Payload))

	default:
		log.Printf("unknown action: %s (mt=%d)", req.Action, mt)
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"error":"UNKNOWN_ACTION"}`))
	}
}
