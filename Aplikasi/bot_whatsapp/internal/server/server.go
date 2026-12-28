package server

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/bot-whatsapp/internal/dependency"
)

type Server struct {
	App  *fiber.App
	Port string
}

func New(d *dependency.Deps) ([2]*Server, error) {
	if d == nil {
		return [2]*Server{}, fmt.Errorf("gagal: dependency kosong")
	}

	normalizeAddr := func(p string) string {
		p = strings.TrimSpace(p)
		if p == "" || p == "None" {
			return ""
		}
		if !strings.Contains(p, ":") {
			return ":" + p
		}
		return p
	}

	httpPort := normalizeAddr(d.HttpRouterPort)
	wsPort := normalizeAddr(d.WebsocketPort)
	if httpPort == "" {
		return [2]*Server{}, fmt.Errorf("gagal: HTTP_ROUTER_PORT belum diisi")
	}
	if wsPort == "" {
		return [2]*Server{}, fmt.Errorf("gagal: WEBSOCKET_PORT belum diisi")
	}
	if httpPort == wsPort {
		return [2]*Server{}, fmt.Errorf("gagal: HTTP_ROUTER_PORT dan WEBSOCKET_PORT tidak boleh sama (%s)", httpPort)
	}

	return [2]*Server{
		{
			App:  fiber.New(fiber.Config{AppName: d.AppName}),
			Port: httpPort,
		},
		{
			App:  fiber.New(fiber.Config{AppName: d.AppName}),
			Port: wsPort,
		},
	}, nil
}

func (s *Server) Listen(addr string) error { return s.App.Listen(s.Port) }
func (s *Server) Shutdown() error          { return s.App.Shutdown() }
