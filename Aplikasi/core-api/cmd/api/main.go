package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"Murot-pa/core-api/internal/environment"
	"Murot-pa/core-api/internal/server"
)

func main() {
	ctx := context.Background()

	env, err := environment.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	conn := env.ConnectAndInit(ctx)

	srv := server.New(conn, env)
	go func(ctx context.Context) {
		if err := srv.Listen(":" + env.AppPort); err != nil {
			log.Fatalf("http server: %v", err)
		}
	}(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	_ = srv.Shutdown()
}
