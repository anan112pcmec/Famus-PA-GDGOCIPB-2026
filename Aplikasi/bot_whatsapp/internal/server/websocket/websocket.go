package websocket

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"Murot-pa/bot-whatsapp/internal/server"
)

type Websocket struct {
	Server *server.Server
}

func New(s *server.Server) (*Websocket, error) {
	if s == nil {
		return nil, fmt.Errorf("gagal: server websocket tidak boleh nil")
	}

	return &Websocket{
		Server: s,
	}, nil
}

func (w *Websocket) Init(ctx context.Context) error {
	if w == nil || w.Server == nil || w.Server.App == nil {
		return fmt.Errorf("gagal: server websocket belum diinisialisasi")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	w.Server.App.Use("/aplikasi-bot", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	w.Server.App.Get("/aplikasi-bot", websocket.New(func(c *websocket.Conn) {
		defer c.Close()

		done := make(chan struct{})
		defer close(done)

		go func() {
			select {
			case <-ctx.Done():
				// Pada Fiber v2 (fasthttp), c.Close() dari goroutine lain diabaikan
				// sampai handler return; tutup raw socket agar ReadMessage() langsung lepas.
				if nc := c.NetConn(); nc != nil {
					if uc, ok := nc.(interface{ UnsafeConn() net.Conn }); ok {
						if raw := uc.UnsafeConn(); raw != nil {
							_ = raw.Close()
							return
						}
					}
				}
				_ = c.Close()
			case <-done:
			}
		}()

		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
					log.Println("websocket read error:", err)
				}
				break
			}

			w.forwardRequest(ctx, c, mt, msg)
		}
	}))

	return nil
}
