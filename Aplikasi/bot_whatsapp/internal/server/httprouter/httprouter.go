// Package httprouter = HTTP internal (core-api -> bot).
package httprouter

import (
	"github.com/gofiber/fiber/v2"

	"Murot-pa/bot-whatsapp/internal/response"
	"Murot-pa/bot-whatsapp/internal/server"
)

type HttpRouter struct {
	Server *server.Server
}

func New(s *server.Server) *HttpRouter {
	out := &HttpRouter{
		Server: s,
	}

	return out
}

func (h *HttpRouter) Init() error {
	v1 := h.Server.App.Group("/api/v1")

	h.registerRoutes(v1)

	return nil
}

func Response(c *fiber.Ctx, r *response.ResponseForm) error {
	return c.Status(int(r.Status)).JSON(fiber.Map{"services": r.Services, "pesan": r.Message, "response_payload": r.Payload})
}
