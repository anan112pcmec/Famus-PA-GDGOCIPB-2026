package server

import (
	"github.com/gofiber/fiber/v2"

	"Murot-pa/bot-whatsapp/internal/dependency"
)

type Server struct {
	App         *fiber.App
	Port        string
	DatabaseUrl string
}

func New(d *dependency.Deps) []*Server {
	var out []*Server = make([]*Server, 2)
	out = append(out,
		&Server{
			App:  fiber.New(fiber.Config{AppName: d.HttpRouterName}),
			Port: d.HttpRouterPort,
		},
		&Server{
			App:         fiber.New(fiber.Config{AppName: d.WebsocketName}),
			DatabaseUrl: d.WMDatabaseUrl,
			Port:        d.WebsocketPort,
		},
	)
	return out
}

func (s *Server) Listen() error   { return s.App.Listen(s.Port) }
func (s *Server) Shutdown() error { return s.App.Shutdown() }
