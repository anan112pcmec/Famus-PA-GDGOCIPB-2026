package websocket

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/response"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (w *Websocket) actionHandshake(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionHandshake"

	if r == nil || c == nil {
		log.Printf("[%s] error: nil request or websocket conn", services)
		return http.StatusBadRequest
	}

	if status := r.Validating(context.Background()); status != http.StatusOK {
		log.Printf("[%s] error: invalid request validation status=%d", services, status)
		raw, _ := json.Marshal(response.NewResponseForm(status, services, map[string]any{
			"event": EventSessionStatus,
			"error": "kredensial_tidak_valid",
		}))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		_ = c.Close()
		return status
	}

	if r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: missing credential or user_id", services)
		raw, _ := json.Marshal(response.NewResponseForm(http.StatusUnauthorized, services, map[string]any{
			"event": EventSessionStatus,
			"error": "kredensial_tidak_valid",
		}))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		_ = c.Close()
		return http.StatusUnauthorized
	}

	userID := r.Credential.ID.String()
	log.Printf("[%s] user_id=%s", services, userID)

	status := SessionUnpaired
	if ud, cacheStatus := cache.GlobalUsersDataCache.GetData(userID); cacheStatus == http.StatusOK && ud != nil {
		ud.Mutex.Lock()
		ud.Websocket = c
		ud.Mutex.Unlock()
		status = SessionPairing // atau sesuaikan dengan status sesi aktif jika ada
	}

	raw, _ := json.Marshal(response.NewResponseForm(http.StatusOK, services, map[string]any{
		"event":   EventSessionStatus,
		"user_id": userID,
		"status":  status,
	}))
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionPairing(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionPairing"

	if r == nil || c == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		if c != nil {
			raw, _ := json.Marshal(response.NewResponseForm(http.StatusBadRequest, services, map[string]any{
				"event": EventSessionStatus,
				"error": "kredensial_tidak_valid",
			}))
			_ = c.WriteMessage(websocket.TextMessage, raw)
		}
		return http.StatusBadRequest
	}

	userID := r.Credential.ID.String()
	log.Printf("[%s] user_id=%s (skipped)", services, userID)

	// TODO: implement pairing logic (skipped)

	raw, _ := json.Marshal(response.NewResponseForm(http.StatusOK, services, map[string]any{
		"event":   EventCodePairing,
		"user_id": userID,
		"status":  SessionPairing,
	}))
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionCheckStatus(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionCheckStatus"

	if r == nil || c == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		if c != nil {
			raw, _ := json.Marshal(response.NewResponseForm(http.StatusBadRequest, services, map[string]any{
				"event": EventSessionStatus,
				"error": "kredensial_tidak_valid",
			}))
			_ = c.WriteMessage(websocket.TextMessage, raw)
		}
		return http.StatusBadRequest
	}

	userID := r.Credential.ID.String()
	status := SessionUnpaired
	inCache := false

	ud, cacheStatus := cache.GlobalUsersDataCache.GetData(userID)
	if cacheStatus == http.StatusOK && ud != nil {
		inCache = true
		status = SessionPairing // atau status aktif sesuai kebutuhan
	}

	log.Printf("[%s] user_id=%s in_cache=%v status=%s", services, userID, inCache, status)

	raw, _ := json.Marshal(response.NewResponseForm(http.StatusOK, services, map[string]any{
		"event":    EventSessionStatus,
		"user_id":  userID,
		"in_cache": inCache,
		"status":   status,
	}))
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionUnpairing(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionUnpairing"

	if r == nil || c == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		if c != nil {
			raw, _ := json.Marshal(response.NewResponseForm(http.StatusBadRequest, services, nil))
			_ = c.WriteMessage(websocket.TextMessage, raw)
		}
		return http.StatusBadRequest
	}

	userID := r.Credential.ID.String()
	log.Printf("[%s] user_id=%s", services, userID)

	u, cacheStatus := cache.GlobalUsersDataCache.GetData(userID)
	if cacheStatus != http.StatusOK || u == nil {
		log.Printf("[%s] error: failed to get user data from cache (user_id=%s, status=%d)", services, userID, cacheStatus)
		if cacheStatus == http.StatusOK {
			cacheStatus = http.StatusNotFound
		}
		raw, _ := json.Marshal(response.NewResponseForm(cacheStatus, services, nil))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return cacheStatus
	}

	if s := u.DeleteUsers(r.Credential.ID); s != http.StatusOK {
		log.Printf("[%s] error: failed to delete user data (user_id=%s, status=%d)", services, userID, s)
		raw, _ := json.Marshal(response.NewResponseForm(s, services, nil))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return s
	}

	raw, _ := json.Marshal(response.NewResponseForm(http.StatusOK, services, nil))
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}

func (w *Websocket) actionSendMessage(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionSendMessage"

	if r == nil || c == nil {
		log.Printf("[%s] error: nil request or websocket conn", services)
		return http.StatusBadRequest
	}

	var p pg_models.ScheduledChat
	if err := json.Unmarshal(r.Payload, &p); err != nil {
		log.Printf("[%s] error: failed to unmarshal payload: %v", services, err)
		raw, _ := json.Marshal(response.NewResponseForm(http.StatusBadRequest, services, nil))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return http.StatusBadRequest
	}

	if p.UserID == uuid.Nil {
		log.Printf("[%s] error: missing user_id in payload (id=%s)", services, p.ID)
		raw, _ := json.Marshal(response.NewResponseForm(http.StatusBadRequest, services, nil))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return http.StatusBadRequest
	}

	log.Printf("[%s] id=%s user_id=%s", services, p.ID, p.UserID)

	u, cacheStatus := cache.GlobalUsersDataCache.GetData(p.UserID.String())
	if cacheStatus != http.StatusOK || u == nil {
		log.Printf("[%s] error: failed to get user data from cache (user_id=%s, status=%d)", services, p.UserID, cacheStatus)
		if cacheStatus == http.StatusOK {
			cacheStatus = http.StatusNotFound
		}
		raw, _ := json.Marshal(response.NewResponseForm(cacheStatus, services, nil))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return cacheStatus
	}

	if s := u.AddSendMessage(context.Background(), &p); s != http.StatusOK {
		log.Printf("[%s] error: failed to add send message (id=%s, user_id=%s, status=%d)", services, p.ID, p.UserID, s)
		raw, _ := json.Marshal(response.NewResponseForm(s, services, nil))
		_ = c.WriteMessage(websocket.TextMessage, raw)
		return s
	}

	raw, _ := json.Marshal(response.NewResponseForm(http.StatusOK, services, nil))
	_ = c.WriteMessage(websocket.TextMessage, raw)
	return http.StatusOK
}
