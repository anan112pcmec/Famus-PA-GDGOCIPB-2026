package users_cache

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/contrib/websocket"

	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (u *UserData) BackgroundProses(ctx context.Context) {
	if u == nil {
		log.Printf("[UserData.BackgroundProses] error: UserData receiver is nil")
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}

	u.Mutex.RLock()
	sendCh := u.SendMessage
	ws := u.Websocket
	u.Mutex.RUnlock()

	if sendCh != nil {
		go u.watchSendMessage(ctx, sendCh, ws)
	}

	go u.pingWebsocket(ctx)
}

func (u *UserData) pingWebsocket(ctx context.Context) {
	ticker := time.NewTicker(20 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			u.Mutex.RLock()
			ws := u.Websocket
			u.Mutex.RUnlock()

			if ws == nil {
				continue
			}

			pongChan := make(chan struct{}, 1)
			ws.SetPongHandler(func(appData string) error {
				select {
				case pongChan <- struct{}{}:
				default:
				}
				return nil
			})

			if err := ws.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second)); err != nil {
				u.Mutex.Lock()
				if u.Websocket == ws {
					_ = u.Websocket.Close()
					u.Websocket = nil
				}
				u.Mutex.Unlock()
				continue
			}

			select {
			case <-ctx.Done():
				return
			case <-pongChan:
				// ada balasan pong, biarin aja
			case <-time.After(15 * time.Second):
				// gaada balasan, hapus websocket-nya aja
				u.Mutex.Lock()
				if u.Websocket == ws {
					_ = u.Websocket.Close()
					u.Websocket = nil
				}
				u.Mutex.Unlock()
			}
		}
	}
}

func (w *UserData) watchSendMessage(ctx context.Context, ch <-chan *pg_models.ScheduledChat, c *websocket.Conn) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}

			// implementasiin disini setelah bot wa selesai di develop
			_ = msg
			_ = c
		}
	}
}
