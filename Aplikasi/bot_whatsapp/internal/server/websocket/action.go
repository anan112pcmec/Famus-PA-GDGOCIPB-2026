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
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (w *Websocket) actionPairing(ctx context.Context, r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionPairing"

	if r == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		return http.StatusBadRequest
	}

	log.Printf("[%s] user_id=%s (skipped)", services, ctx, r.Credential.ID.String())

	pa, err := bot.NewBot(ctx, r.Credential.ID)
	if err != nil {

	}
	cancel := pa.Run(ctx)
	u, status := cache.GlobalUsersDataCache.GetData(r.Credential.ID.String())
	if status != http.StatusOK {
		cancel()
	}

	u.AddCancelBotActive(cancel)

	return http.StatusOK
}

func (w *Websocket) actionCheckStatus(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionCheckStatus"

	if r == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
		return http.StatusBadRequest
	}

	userID := r.Credential.ID.String()

	ud, cacheStatus := cache.GlobalUsersDataCache.GetData(userID)
	if cacheStatus == http.StatusOK && ud != nil {
	}

	// Kalo ada ya update koneksi websocket nya dengan yang baru di cache
	// Kalo tidak berikan response

	log.Printf("[%s] user_id=%s in_cache=%v status=%s", services, userID)
	return http.StatusOK
}

func (w *Websocket) actionUnpairing(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionUnpairing"

	if r == nil || r.Credential == nil || r.Credential.ID == uuid.Nil {
		log.Printf("[%s] error: invalid request or credential", services)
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
		return cacheStatus
	}

	if s := u.DeleteUsers(r.Credential.ID); s != http.StatusOK {
		log.Printf("[%s] error: failed to delete user data (user_id=%s, status=%d)", services, userID, s)
		return s
	}

	return http.StatusOK
}

func (w *Websocket) actionSendMessage(r *WsFromUserRequest, c *websocket.Conn) int {
	const services string = "ActionSendMessage"

	if r == nil {
		log.Printf("[%s] error: nil request", services)
		return http.StatusBadRequest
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

	log.Printf("[%s] id=%s user_id=%s", services, p.ID, p.UserID)

	u, cacheStatus := cache.GlobalUsersDataCache.GetData(p.UserID.String())
	if cacheStatus != http.StatusOK || u == nil {
		log.Printf("[%s] error: failed to get user data from cache (user_id=%s, status=%d)", services, p.UserID, cacheStatus)
		if cacheStatus == http.StatusOK {
			cacheStatus = http.StatusNotFound
		}
		return cacheStatus
	}

	if s := u.AddSendMessage(context.Background(), &p); s != http.StatusOK {
		log.Printf("[%s] error: failed to add send message (id=%s, user_id=%s, status=%d)", services, p.ID, p.UserID, s)
		return s
	}

	return http.StatusOK
}
