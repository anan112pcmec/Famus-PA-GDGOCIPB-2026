package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"famus-pa/message-processor-api/internal/ai"
	"famus-pa/message-processor-api/internal/config"
	"famus-pa/message-processor-api/internal/server"
	"famus-pa/message-processor-api/internal/storage"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	db, err := storage.OpenPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	meili := storage.NewMeili(cfg.MeiliURL, cfg.MeiliAPIKey)

	media, err := storage.NewMediaStore(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioUseSSL)
	if err != nil {
		log.Fatalf("minio: %v", err)
	}
	if err := media.EnsureBucket(ctx); err != nil {
		log.Fatalf("minio bucket: %v", err)
	}

	var aiClient ai.Client
	if cfg.GeminiAPIKey != "" {
		aiClient, err = ai.NewGemini(ctx, cfg.GeminiAPIKey, cfg.GeminiModel)
		if err != nil {
			log.Fatalf("gemini: %v", err)
		}
	} else {
		log.Println("GEMINI_API_KEY kosong, fitur AI nonaktif")
	}

	srv := server.New(server.Deps{Cfg: cfg, DB: db, Meili: meili, Media: media, AI: aiClient})
	go func() {
		if err := srv.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	_ = srv.Shutdown()
}
