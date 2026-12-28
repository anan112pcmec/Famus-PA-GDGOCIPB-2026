// Package httprouter = HTTP internal (core-api -> bot).
package httprouter

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/bot-whatsapp/internal/response"
	"Murot-pa/bot-whatsapp/internal/server"
)

type HttpRouter struct {
	Server *server.Server
}

func New(s *server.Server) (*HttpRouter, error) {
	if s == nil || s.App == nil {
		return nil, fmt.Errorf("gagal: server HTTP belum diinisialisasi")
	}

	return &HttpRouter{
		Server: s,
	}, nil
}

func (h *HttpRouter) Init(ctx context.Context) error {
	if h == nil || h.Server == nil || h.Server.App == nil {
		return fmt.Errorf("gagal: server HTTP belum diinisialisasi")
	}

	v1 := h.Server.App.Group("/api/v1")

	h.registerRoutes(ctx, v1)

	return nil
}

func Response(c *fiber.Ctx, r *response.ResponseForm) error {
	return c.Status(int(r.Status)).JSON(fiber.Map{"services": r.Services, "pesan": r.Message, "response_payload": r.Payload})
}
