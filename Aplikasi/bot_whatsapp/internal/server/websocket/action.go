package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/bot"
	"Murot-pa/bot-whatsapp/internal/cache"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (w *Websocket) actionPairing(ctx context.Context, r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionPairing"

	if r == nil || c == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		if c != nil {
			_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		}
		return http.StatusBadRequest
	}

	if valStatus := r.Validating(ctx); valStatus != http.StatusOK {
		log.Printf("[%s] error: credential validation failed (user_id=%s, status=%d)", services, r.Credential.ID, valStatus)
		_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		return valStatus
	}

	log.Printf("[%s] user_id=%s", services, r.Credential.ID.String())

	pa, err := bot.NewBot(ctx, r.Credential.ID, c)
	if err != nil || pa == nil {
		log.Printf("[%s] error: failed to initialize bot (user_id=%s, err=%v)", services, r.Credential.ID, err)
		return http.StatusInternalServerError
	}

	cancel := pa.Run(ctx)
	u, status := cache.GlobalUsersDataCache.GetData(r.Credential.ID.String())
	if status != http.StatusOK || u == nil {
		if cancel != nil {
			cancel() // ganti cancel(context.Canceled) jika masih pakai context.CancelCauseFunc
		}
		log.Printf("[%s] error: failed to get user data from cache (user_id=%s, status=%d)", services, r.Credential.ID, status)
		if status == http.StatusOK {
			return http.StatusNotFound
		}
		return status
	}

	u.AddCancelBotActive(cancel)
	return http.StatusOK
}

func (w *Websocket) actionCheckStatus(ctx context.Context, r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionCheckStatus"

	if r == nil || c == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		if c != nil {
			_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		}
		return http.StatusBadRequest
	}

	if valStatus := r.Validating(ctx); valStatus != http.StatusOK {
		log.Printf("[%s] error: credential validation failed (user_id=%s, status=%d)", services, r.Credential.ID, valStatus)
		_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		return valStatus
	}

	userID := r.Credential.ID.String()

	ud, cacheStatus := cache.GlobalUsersDataCache.GetData(userID)
	if cacheStatus == http.StatusOK && ud != nil {
		// Kirim event dulu sebelum AddWebsocketConnection agar koneksi yang gagal ditulis
		// tidak ikut tersimpan di cache dan menghindari race dengan goroutine bot pada koneksi baru.
		if err := c.WriteJSON(websocket_event.NewValidateSessionStatusEvent(websocket_event.Connected)); err != nil {
			log.Printf("[%s] error: failed to send connected status (user_id=%s, err=%v)", services, userID, err)
			return http.StatusInternalServerError
		}
		ud.AddWebsocketConnection(c)
		log.Printf("[%s] user_id=%s in_cache=%v status=%s", services, userID, true, websocket_event.Connected)
		return http.StatusOK
	}

	if err := c.WriteJSON(websocket_event.NewValidateSessionStatusEvent(websocket_event.NotConnected)); err != nil {
		log.Printf("[%s] warn: failed to send not connected status (user_id=%s, err=%v)", services, userID, err)
		return http.StatusInternalServerError
	}

	log.Printf("[%s] user_id=%s in_cache=%v status=%s", services, userID, false, websocket_event.NotConnected)
	return http.StatusOK
}

func (w *Websocket) actionUnpairing(ctx context.Context, r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionUnpairing"

	if r == nil || c == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		if c != nil {
			_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		}
		return http.StatusBadRequest
	}

	if valStatus := r.Validating(ctx); valStatus != http.StatusOK {
		log.Printf("[%s] error: credential validation failed (user_id=%s, status=%d)", services, r.Credential.ID, valStatus)
		_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		return valStatus
	}

	userID := r.Credential.ID.String()
	log.Printf("[%s] user_id=%s", services, userID)

	u, cacheStatus := cache.GlobalUsersDataCache.GetData(userID)
	if cacheStatus != http.StatusOK || u == nil {
		log.Printf("[%s] error: failed to get user data from cache (user_id=%s, status=%d)", services, userID, cacheStatus)
		if cacheStatus == http.StatusOK {
			cacheStatus = http.StatusNotFound
		}
		return cacheStatus
	}

	if s := u.DeleteUsers(r.Credential.ID); s != http.StatusOK {
		log.Printf("[%s] error: failed to delete user data (user_id=%s, status=%d)", services, userID, s)
		return s
	}

	return http.StatusOK
}

func (w *Websocket) actionSendMessage(ctx context.Context, r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionSendMessage"

	if r == nil || c == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		if c != nil {
			_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		}
		return http.StatusBadRequest
	}

	if valStatus := r.Validating(ctx); valStatus != http.StatusOK {
		log.Printf("[%s] error: credential validation failed (user_id=%s, status=%d)", services, r.Credential.ID, valStatus)
		_ = c.WriteJSON(websocket_event.NewCredentialNotValid())
		return valStatus
	}

	var p pg_models.ScheduledChat
	if err := json.Unmarshal(r.Payload, &p); err != nil {
		log.Printf("[%s] error: failed to unmarshal payload: %v", services, err)
		return http.StatusBadRequest
	}

	if p.UserID == uuid.Nil {
		log.Printf("[%s] error: missing user_id in payload (id=%s)", services, p.ID)
		return http.StatusBadRequest
	}

	if p.UserID != r.Credential.ID {
		log.Printf("[%s] error: user_id mismatch (cred_user_id=%s, payload_user_id=%s)", services, r.Credential.ID, p.UserID)
		return http.StatusForbidden
	}

	log.Printf("[%s] id=%s user_id=%s", services, p.ID, p.UserID)

	u, cacheStatus := cache.GlobalUsersDataCache.GetData(p.UserID.String())
	if cacheStatus != http.StatusOK || u == nil {
		log.Printf("[%s] error: failed to get user data from cache (user_id=%s, status=%d)", services, p.UserID, cacheStatus)
		if cacheStatus == http.StatusOK {
			cacheStatus = http.StatusNotFound
		}
		return cacheStatus
	}

	if s := u.AddSendMessage(ctx, &p); s != http.StatusOK {
		log.Printf("[%s] error: failed to add send message (id=%s, user_id=%s, status=%d)", services, p.ID, p.UserID, s)
		return s
	}

	return http.StatusOK
}
