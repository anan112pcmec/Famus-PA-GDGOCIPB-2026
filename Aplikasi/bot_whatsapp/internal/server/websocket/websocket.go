package websocket

import (
	"context"
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"Murot-pa/bot-whatsapp/internal/server"
)

type Websocket struct {
	Server *server.Server
}

func New(s *server.Server) *Websocket {
	out := &Websocket{
		Server: s,
	}

	return out
}

func (w *Websocket) Init(ctx context.Context) error {
	w.Server.App.Use("/aplikasi-bot", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	w.Server.App.Get("/aplikasi-bot", websocket.New(func(c *websocket.Conn) {
		defer c.Close()

		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				log.Println("websocket read error:", err)
				break
			}

			w.forwardRequest(ctx, c, mt, msg)
		}
	}))

	return nil
}
