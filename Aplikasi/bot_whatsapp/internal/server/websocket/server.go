// Package websocket = server publik untuk web-dashboard.
package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/bot"
	"Murot-pa/bot-whatsapp/internal/enums"
)

// conn membuat penulisan aman dipakai banyak goroutine.
type conn struct {
	mu     sync.Mutex
	ws     *websocket.Conn
	closed bool
}

func (c *conn) Send(v any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return net.ErrClosed
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return c.ws.WriteJSON(v)
}

func (c *conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	return c.ws.Close()
}

func New(m *bot.Manager) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "Murot-pa bot (websocket)"})
	app.Use(recover.New())
	app.Use("/api/v1/bot-application", func(c *fiber.Ctx) error {
		if !websocket.IsWebSocketUpgrade(c) {
			return fiber.ErrUpgradeRequired
		}
		return c.Next()
	})
	app.Get("/api/v1/bot-application", websocket.New(func(ws *websocket.Conn) { serve(m, ws) }))
	return app
}

func serve(m *bot.Manager, ws *websocket.Conn) {
	ws.SetReadLimit(64 << 10)
	c := &conn{ws: ws}
	var userID string // kosong = belum handshake
	defer func() {
		if userID != "" && m.Cache.UnbindConn(userID, c) {
			go m.CancelPairing(userID) // dashboard putus saat pairing: batalkan pembuatan bot
		}
		_ = c.Close()
	}()

	// Handshake wajib selesai dalam 10 detik.
	_ = ws.SetReadDeadline(time.Now().Add(10 * time.Second))
	for {
		_, raw, err := ws.ReadMessage()
		if err != nil {
			return
		}
		var req enums.WsFromUserRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			sendError(c, enums.EventSessionStatus, badRequest("json tidak valid"))
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		if userID == "" {
			userID = handshake(ctx, m, c, req)
			cancel()
			if userID == "" {
				return
			}
			_ = ws.SetReadDeadline(time.Time{})
			continue
		}
		dispatch(ctx, m, c, userID, req)
		cancel()
	}
}

func badRequest(msg string) error {
	return enums.NewError(http.StatusBadRequest, "request_salah", msg)
}

func sendError(c *conn, event enums.AppEvent, err error) {
	var e *enums.Error
	if !errors.As(err, &e) {
		e = enums.NewError(http.StatusInternalServerError, "gagal", "terjadi kesalahan")
	}
	_ = c.Send(enums.WsFromApplicationRequest{Event: event, Payload: e})
}

// handshake hanya mengikat koneksi ke user_id (belum ada auth). "" = gagal.
func handshake(ctx context.Context, m *bot.Manager, c *conn, req enums.WsFromUserRequest) string {
	var in struct {
		UserID string `json:"user_id"`
	}
	if req.Action != enums.ActionHandshake || json.Unmarshal(req.Payload, &in) != nil || in.UserID == "" {
		sendError(c, enums.EventSessionStatus, badRequest("handshake wajib: user_id"))
		return ""
	}
	if old := m.Cache.BindConn(in.UserID, c); old != nil {
		_ = old.Close()
	}
	sendStatus(ctx, m, c, in.UserID)
	return in.UserID
}

func sendStatus(ctx context.Context, m *bot.Manager, c *conn, userID string) {
	status, err := m.Status(ctx, userID)
	if err != nil {
		sendError(c, enums.EventSessionStatus, err)
		return
	}
	_ = c.Send(enums.WsFromApplicationRequest{Event: enums.EventSessionStatus, Payload: status})
}

func dispatch(ctx context.Context, m *bot.Manager, c *conn, userID string, req enums.WsFromUserRequest) {
	switch req.Action {
	case enums.ActionPairing:
		if err := m.Pair(userID); err != nil {
			sendError(c, enums.EventCodePairing, err)
		}
	case enums.ActionCheckStatus:
		sendStatus(ctx, m, c, userID)
	case enums.ActionUnpairing:
		// sukses -> event UNPAIRED dikirim goroutine bot
		if err := m.Unpair(ctx, userID); err != nil {
			sendError(c, enums.EventUnpaired, err)
		}
	case enums.ActionSendMessage:
		sendMessage(ctx, m, c, userID, req.Payload)
	default:
		sendError(c, enums.EventSessionStatus, badRequest("action tidak dikenal"))
	}
}

func sendMessage(ctx context.Context, m *bot.Manager, c *conn, userID string, payload json.RawMessage) {
	var in struct {
		Decision  string `json:"decision"` // approve | reject | send_now (Realtime_Unsafe)
		DraftID   string `json:"draft_id"`
		TargetJID string `json:"target_jid"`
		Text      string `json:"text"`
	}
	if json.Unmarshal(payload, &in) != nil {
		sendError(c, enums.EventSendResult, badRequest("payload tidak valid"))
		return
	}
	if in.Decision == "send_now" && in.DraftID == "" {
		in.DraftID = uuid.Must(uuid.NewV7()).String()
	}
	if in.DraftID == "" {
		sendError(c, enums.EventSendResult, badRequest("draft_id wajib"))
		return
	}
	result := map[string]string{"draft_id": in.DraftID, "status": "rejected"}
	switch in.Decision {
	case "reject":
	case "approve", "send_now":
		if in.TargetJID == "" || in.Text == "" {
			sendError(c, enums.EventSendResult, badRequest("target_jid dan text wajib"))
			return
		}
		var messageID string
		err := m.Do(ctx, userID, func(ctx context.Context, b *bot.Bot) (err error) {
			if in.Decision == "send_now" && !b.UnsafeRealtime() {
				return enums.NewError(http.StatusConflict, "fitur_realtime_unsafe_tidak_aktif", "kirim seketika hanya di mode unsafe_realtime_monitoring")
			}
			messageID, err = b.Send(ctx, in.DraftID, in.TargetJID, in.Text)
			return err
		})
		if err != nil {
			event := enums.EventSendResult
			if in.Decision == "send_now" {
				event = enums.EventSendFailed // notifikasi gagal kirim seketika
			}
			sendError(c, event, err)
			return
		}
		result["status"], result["wa_message_id"] = "sent", messageID
	default:
		sendError(c, enums.EventSendResult, badRequest("decision harus approve, reject, atau send_now"))
		return
	}
	_ = c.Send(enums.WsFromApplicationRequest{Event: enums.EventSendResult, Payload: result})
}
