// Package server = HTTP API (Fiber): API untuk dashboard + endpoint internal untuk bot.
package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"Murot-pa/core-api/internal/environment"
	"Murot-pa/core-api/internal/response"
)

type Server struct {
	app  *fiber.App
	conn *environment.Connection
}

func New(conn *environment.Connection) *Server {
	s := &Server{
		app:  fiber.New(fiber.Config{AppName: "MUROT-PA-CORE-API"}),
		conn: conn,
	}
	s.app.Use(recover.New(), logger.New())
	s.routes()
	return s
}

func (s *Server) Listen(addr string) error { return s.app.Listen(addr) }
func (s *Server) Shutdown() error          { return s.app.Shutdown() }

func (s *Server) routes() {
	v1 := s.app.Group("/api/v1")

	s.registerCoreRoutes(v1)
}

func Response(c *fiber.Ctx, r *response.ResponseForm) error {
	return c.Status(int(r.Status)).JSON(fiber.Map{"services": r.Services, "pesan": r.Message, "response_payload": r.Payload})
}
