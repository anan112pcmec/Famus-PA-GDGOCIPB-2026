// Package cache = cache in-memory per user_id, semua akses lewat mutex.
package users_cache

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type InternalUsersDataCache struct {
	Mutex           sync.RWMutex
	DeleteUsersData chan string
	UsersDataCache  map[string]*UserData
}

func NewInternalUsersDataCache() InternalUsersDataCache {
	return InternalUsersDataCache{
		Mutex:           sync.RWMutex{},
		DeleteUsersData: make(chan string, 100),
		UsersDataCache:  make(map[string]*UserData),
	}
}

func (i *InternalUsersDataCache) GetDeleteChannel() chan<- string {
	if i == nil {
		return nil
	}

	i.Mutex.Lock()
	defer i.Mutex.Unlock()

	return i.DeleteUsersData
}

func (i *InternalUsersDataCache) Add(u *UserData) int {
	if i == nil {
		log.Printf("[InternalUsersDataCache.Add] error: cache receiver is nil")
		return http.StatusBadRequest
	}
	if u == nil || u.Users == nil || u.Users.ID == uuid.Nil {
		log.Printf("[InternalUsersDataCache.Add] error: bad request, invalid UserData or nil Users/ID (user_data=%+v)", u)
		return http.StatusBadRequest
	}

	i.Mutex.Lock()
	defer i.Mutex.Unlock()

	if i.UsersDataCache == nil {
		i.UsersDataCache = make(map[string]*UserData)
	}

	id := u.Users.ID.String()
	if _, ok := i.UsersDataCache[id]; ok {
		log.Printf("[InternalUsersDataCache.Add] error: conflict, user already exists in cache (user_id=%s)", id)
		return http.StatusConflict
	}

	u.Mutex.Lock()
	u.Delete = i.DeleteUsersData
	u.Mutex.Unlock()

	i.UsersDataCache[id] = u

	fmt.Println("WWW, AddData Berhasil")
	return http.StatusOK
}

func (i *InternalUsersDataCache) GetData(userID string) (*UserData, int) {
	if i == nil {
		log.Printf("[InternalUsersDataCache.GetData] error: cache receiver is nil (user_id=%q)", userID)
		return nil, http.StatusBadRequest
	}

	id := strings.TrimSpace(userID)
	if id == "" {
		log.Printf("[InternalUsersDataCache.GetData] error: bad request, empty user ID (raw_user_id=%q)", userID)
		return nil, http.StatusBadRequest
	}

	if _, err := uuid.Parse(id); err != nil {
		log.Printf("[InternalUsersDataCache.GetData] error: bad request, invalid UUID format (user_id=%q, err=%v)", id, err)
		return nil, http.StatusBadRequest
	}

	i.Mutex.RLock()
	defer i.Mutex.RUnlock()

	if i.UsersDataCache == nil {
		log.Printf("[InternalUsersDataCache.GetData] error: not found, UsersDataCache map is nil (user_id=%s)", id)
		return nil, http.StatusNotFound
	}

	ud, ok := i.UsersDataCache[id]
	if !ok || ud == nil {
		log.Printf("[InternalUsersDataCache.GetData] error: not found, user data not in cache (user_id=%s)", id)
		return nil, http.StatusNotFound
	}

	return ud, http.StatusOK
}

func (i *InternalUsersDataCache) WatchDeleteUserData(ctx context.Context) {
	if i == nil {
		log.Printf("[InternalUsersDataCache.WatchDeleteUserData] error: cache receiver is nil")
		return
	}

	if i.DeleteUsersData == nil {
		log.Printf("[InternalUsersDataCache.WatchDeleteUserData] error: DeleteUsersData channel is nil")
		return
	}

	for {
		select {
		case <-ctx.Done():
			log.Printf("[InternalUsersDataCache.WatchDeleteUserData] info: context cancelled, stopping watcher (reason=%v)", ctx.Err())
			return

		case rawID, ok := <-i.DeleteUsersData:
			if !ok {
				log.Printf("[InternalUsersDataCache.WatchDeleteUserData] error: DeleteUsersData channel closed unexpectedly")
				return
			}

			userID := strings.TrimSpace(rawID)
			if userID == "" {
				log.Printf("[InternalUsersDataCache.WatchDeleteUserData] error: received empty user ID from DeleteUsersData channel")
				continue
			}

			if _, err := uuid.Parse(userID); err != nil {
				log.Printf("[InternalUsersDataCache.WatchDeleteUserData] error: invalid UUID received from DeleteUsersData channel (raw_id=%q, err=%v)", rawID, err)
				continue
			}

			i.Mutex.Lock()
			var ud *UserData
			var exists bool
			if i.UsersDataCache != nil {
				ud, exists = i.UsersDataCache[userID]
				if exists {
					delete(i.UsersDataCache, userID)
				}
			}
			i.Mutex.Unlock()

			if !exists || ud == nil {
				log.Printf("[InternalUsersDataCache.WatchDeleteUserData] error: user data not found in cache for deletion (user_id=%s)", userID)
				continue
			}

			ud.Mutex.Lock()
			ws := ud.Websocket
			ud.Websocket = nil
			ud.Delete = nil
			ud.Mutex.Unlock()

			if ws != nil {
				if err := ws.Close(); err != nil {
					log.Printf("[InternalUsersDataCache.WatchDeleteUserData] error: failed to close websocket connection (user_id=%s, err=%v)", userID, err)
				}
			}
		}
	}
}
