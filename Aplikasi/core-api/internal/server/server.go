// Package server = HTTP API (Fiber): API untuk dashboard + endpoint internal untuk bot.
package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"Murot-pa/core-api/internal/environment"
	"Murot-pa/core-api/internal/response"
	mIO_init "Murot-pa/core-api/internal/storage/minio/init"
)

type Server struct {
	app  *fiber.App
	conn *environment.Connection
}

func New(conn *environment.Connection, deps *environment.Deps) *Server {
	s := &Server{
		app:  fiber.New(fiber.Config{AppName: "MUROT-PA-CORE-API"}),
		conn: conn,
	}
	s.app.Use(recover.New(), logger.New())

	// CORS hanya dipasang kalau origin diisi di .env (ACCESS_CORS_*), pisahkan dengan koma.
	// Kosong = tanpa header CORS (perilaku lama). Bot WhatsApp memanggil server-to-server, tidak butuh CORS.
	if deps != nil {
		var origins []string
		for _, o := range []string{deps.AccessCorsWebDashboard, deps.AccessCorsBotWhatsApp} {
			if o = strings.TrimSpace(o); o != "" {
				origins = append(origins, o)
			}
		}
		if len(origins) > 0 {
			s.app.Use(cors.New(cors.Config{AllowOrigins: strings.Join(origins, ",")}))
		}
	}

	s.routes()
	return s
}

func (s *Server) Listen(addr string) error { return s.app.Listen(addr) }
func (s *Server) Shutdown() error          { return s.app.Shutdown() }

func (s *Server) routes() {
	s.app.Get("/health", s.health)

	v1 := s.app.Group("/api/v1")

	s.registerCoreRoutes(v1)
}

func Response(c *fiber.Ctx, r *response.ResponseForm) error {
	return c.Status(int(r.Status)).JSON(fiber.Map{"services": r.Services, "pesan": r.Message, "response_payload": r.Payload})
}

// GET /health — cek Postgres, MinIO, dan Meilisearch. 200 kalau semua ok, 503 kalau ada yang gagal.
func (s *Server) health(c *fiber.Ctx) error {
	const services string = "Health"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result := fiber.Map{"postgres": "ok", "minio": "ok", "meilisearch": "ok"}
	status := http.StatusOK

	// Postgres
	if s.conn == nil || s.conn.PG == nil {
		result["postgres"] = "tidak terkoneksi"
		status = http.StatusServiceUnavailable
	} else if sqlDB, err := s.conn.PG.DB(); err != nil {
		result["postgres"] = err.Error()
		status = http.StatusServiceUnavailable
	} else if err := sqlDB.PingContext(ctx); err != nil {
		result["postgres"] = err.Error()
		status = http.StatusServiceUnavailable
	}

	// MinIO
	if s.conn == nil {
		result["minio"] = "tidak terkoneksi"
		status = http.StatusServiceUnavailable
	} else if err := mIO_init.Ping(ctx, s.conn.MO); err != nil {
		result["minio"] = err.Error()
		status = http.StatusServiceUnavailable
	}

	// Meilisearch (GET /health bawaan Meilisearch, tanpa API key)
	if s.conn == nil || s.conn.MSHost == "" {
		result["meilisearch"] = "tidak terkoneksi"
		status = http.StatusServiceUnavailable
	} else if req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.conn.MSHost+"/health", nil); err != nil {
		result["meilisearch"] = err.Error()
		status = http.StatusServiceUnavailable
	} else if resp, err := http.DefaultClient.Do(req); err != nil {
		result["meilisearch"] = err.Error()
		status = http.StatusServiceUnavailable
	} else {
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			result["meilisearch"] = resp.Status
			status = http.StatusServiceUnavailable
		}
	}

	return Response(c, response.NewResponseForm(status, services, result))
}
