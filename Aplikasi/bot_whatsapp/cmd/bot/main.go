// Main goroutine: provisioning, menyalakan http_router & websocket, lalu shutdown.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // zona waktu WIB & Pasifik tersedia walau OS tidak punya tzdata

	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" untuk sqlstore whatsmeow
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"

	"Murot-pa/bot-whatsapp/internal/bot"
	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/config"
	"Murot-pa/bot-whatsapp/internal/core"
	"Murot-pa/bot-whatsapp/internal/httprouter"
	"Murot-pa/bot-whatsapp/internal/websocket"
)

func main() {
	cfg := config.Load()
	if cfg.ServerKeyAES == "" {
		log.Fatal("SERVER_KEY_AES256_GCM wajib diisi")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := sqlstore.New(ctx, "pgx", cfg.DatabaseURL, waLog.Stdout("Database", "INFO", true))
	if err != nil {
		log.Fatalf("store whatsmeow: %v", err)
	}
	manager := bot.NewManager(cfg, store, core.New(cfg.CoreAPIURL), cache.New())

	go loadRateLimits(ctx, manager)
	go manager.RecoverAll(ctx) // Pemulihan Sesi saat aplikasi menyala

	httpApp := httprouter.New(manager) // goroutine http_router
	wsApp := websocket.New(manager)    // goroutine websocket
	listen(httpApp, cfg.HTTPAddr)
	listen(wsApp, cfg.WSAddr)

	<-ctx.Done()
	log.Println("shutting down...")
	_ = httpApp.ShutdownWithTimeout(5 * time.Second)
	_ = wsApp.ShutdownWithTimeout(5 * time.Second)
	manager.Shutdown() // disconnect, bukan logout
}

func listen(app *fiber.App, addr string) {
	go func() {
		if err := app.Listen(addr); err != nil {
			log.Fatalf("listen %s: %v", addr, err)
		}
	}()
}

// loadRateLimits mengisi cache model_rate_limit dari core-api; diulang berkala kalau belum bisa dihubungi.
func loadRateLimits(ctx context.Context, m *bot.Manager) {
	for ctx.Err() == nil {
		list, err := m.Core.ModelRateLimits(ctx)
		if err == nil {
			all := map[string]cache.RateLimit{}
			for _, l := range list {
				if l.Model != nil && l.RPD != nil && l.TPM != nil {
					all[*l.Model] = cache.RateLimit{RPD: *l.RPD, TPM: *l.TPM}
				}
			}
			m.Cache.ReplaceRateLimits(all)
			return
		}
		log.Printf("ambil model_rate_limit: %v", err)
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Second):
		}
	}
}
