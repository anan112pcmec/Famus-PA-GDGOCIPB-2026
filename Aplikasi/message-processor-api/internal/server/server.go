// Package server = HTTP API (Fiber): API untuk dashboard + endpoint internal untuk bot.
package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/meilisearch/meilisearch-go"
	"gorm.io/gorm"

	"famus-pa/message-processor-api/internal/ai"
	"famus-pa/message-processor-api/internal/config"
	"famus-pa/message-processor-api/internal/storage"
)

// Deps = semua dependensi yang dibutuhkan handler. Tambah field di sini kalau ada service baru.
type Deps struct {
	Cfg   config.Config
	DB    *gorm.DB
	Meili meilisearch.ServiceManager
	Media *storage.MediaStore // MinIO (file media)
	AI    ai.Client // boleh nil kalau GEMINI_API_KEY kosong
}

type Server struct {
	app  *fiber.App
	deps Deps
}

func New(deps Deps) *Server {
	s := &Server{
		app:  fiber.New(fiber.Config{AppName: "famus-pa message-processor-api"}),
		deps: deps,
	}
	s.app.Use(recover.New(), logger.New())
	s.routes()
	return s
}

func (s *Server) Listen(addr string) error { return s.app.Listen(addr) }
func (s *Server) Shutdown() error          { return s.app.Shutdown() }

func (s *Server) routes() {
	s.app.Get("/health", s.health)

	// ---- Internal: dipanggil bot WhatsApp ----
	internal := s.app.Group("/internal/v1", s.requireToken)
	internal.Post("/ingest/messages", s.ingestMessage)
	internal.Post("/ingest/media", notImplemented) // TODO: cek izin media -> filter/klasifikasi -> simpan ke MinIO

	// ---- Publik: dipanggil Web Dashboard (lewat proxy /api) ----
	v1 := s.app.Group("/api/v1")

	auth := v1.Group("/auth")
	auth.Post("/register", notImplemented)
	auth.Post("/login", notImplemented)
	auth.Post("/logout", notImplemented)
	auth.Get("/me", notImplemented)

	wa := v1.Group("/whatsapp")
	wa.Get("/status", notImplemented)
	wa.Post("/pairing", notImplemented)   // -> bot POST /internal/pairing
	wa.Delete("/pairing", notImplemented) // -> bot DELETE /internal/pairing

	v1.Get("/overview", notImplemented)
	v1.Get("/summaries", notImplemented)
	v1.Get("/chats", notImplemented)
	v1.Get("/priority", notImplemented)
	v1.Get("/activity", notImplemented)
	v1.Get("/transactions", notImplemented)
	v1.Get("/media/:id", notImplemented) // TODO: presigned URL / stream dari MinIO
	v1.Post("/assistant/ask", notImplemented)

	settings := v1.Group("/settings")
	settings.Get("/", notImplemented)
	settings.Put("/", notImplemented)
}

func (s *Server) requireToken(c *fiber.Ctx) error {
	if c.Get("X-Internal-Token") != s.deps.Cfg.InternalToken {
		return fiber.ErrUnauthorized
	}
	return c.Next()
}

func notImplemented(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{"error": "not implemented"})
}

func (s *Server) health(c *fiber.Ctx) error {
	status := fiber.Map{"status": "ok"}

	if sqlDB, err := s.deps.DB.DB(); err != nil || sqlDB.Ping() != nil {
		status["postgres"] = "down"
	} else {
		status["postgres"] = "up"
	}
	if _, err := s.deps.Meili.Health(); err != nil {
		status["meilisearch"] = "down"
	} else {
		status["meilisearch"] = "up"
	}
	if err := s.deps.Media.Ping(c.Context()); err != nil {
		status["minio"] = "down"
	} else {
		status["minio"] = "up"
	}
	status["gemini"] = s.deps.AI != nil
	return c.JSON(status)
}

// ingestMessage menerima pesan dari bot.
// TODO: filter (excluded list) -> klasifikasi (AI) -> simpan ke Meilisearch.
func (s *Server) ingestMessage(c *fiber.Ctx) error {
	var body map[string]any
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "payload tidak valid")
	}
	return c.SendStatus(fiber.StatusAccepted)
}
