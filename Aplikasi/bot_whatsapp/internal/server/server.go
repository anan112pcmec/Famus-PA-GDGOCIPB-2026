// Package server = HTTP API internal bot (dipanggil oleh Message-Processor-API).
package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"famus-pa/bot-whatsapp/internal/whatsapp"
)

type Server struct {
	app   *fiber.App
	wa    *whatsapp.Client
	token string
}

func New(wa *whatsapp.Client, internalToken string) *Server {
	s := &Server{
		app:   fiber.New(fiber.Config{AppName: "famus-pa bot-whatsapp"}),
		wa:    wa,
		token: internalToken,
	}
	s.app.Use(recover.New(), logger.New())
	s.routes()
	return s
}

func (s *Server) Listen(addr string) error { return s.app.Listen(addr) }
func (s *Server) Shutdown() error          { return s.app.Shutdown() }

func (s *Server) routes() {
	s.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	internal := s.app.Group("/internal", s.requireToken)
	internal.Get("/status", s.status)
	internal.Post("/pairing", s.pair)
	internal.Delete("/pairing", s.unpair)

	// TODO: POST /internal/send       -> kirim balasan (Human-in-the-Loop)
	// TODO: POST /internal/schedules  -> sinkron jadwal chat otomatis
	// TODO: PUT  /internal/persona    -> update persona idle
}

func (s *Server) requireToken(c *fiber.Ctx) error {
	if c.Get("X-Internal-Token") != s.token {
		return fiber.ErrUnauthorized
	}
	return c.Next()
}

func (s *Server) status(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"paired":    s.wa.IsPaired(),
		"connected": s.wa.IsConnected(),
	})
}

func (s *Server) pair(c *fiber.Ctx) error {
	var body struct {
		Phone string `json:"phone"` // contoh: 628123456789
	}
	if err := c.BodyParser(&body); err != nil || body.Phone == "" {
		return fiber.NewError(fiber.StatusBadRequest, "phone wajib diisi")
	}
	code, err := s.wa.Pair(c.Context(), body.Phone)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"code": code})
}

func (s *Server) unpair(c *fiber.Ctx) error {
	if err := s.wa.Unpair(c.Context()); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
