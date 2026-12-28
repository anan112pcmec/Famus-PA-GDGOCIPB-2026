// Main goroutine: provisioning, menyalakan http_router & websocket, lalu shutdown.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	_ "time/tzdata" // zona waktu WIB & Pasifik tersedia walau OS tidak punya tzdata

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" untuk sqlstore whatsmeow

	"Murot-pa/bot-whatsapp/internal/dependency"
	"Murot-pa/bot-whatsapp/internal/server"
	"Murot-pa/bot-whatsapp/internal/server/httprouter"
	"Murot-pa/bot-whatsapp/internal/server/websocket"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	deps, err := dependency.LoadWithEnv(ctx)
	if err != nil {
		return
	}

	servers, errs := server.New(deps)
	if errs != nil {
		return
	}

	httpRouterServer, webSocketServer := servers[0], servers[1]

	httpRouter, errhr := httprouter.New(httpRouterServer)
	webSocket, errws := websocket.New(webSocketServer)

	if errhr != nil || errws != nil {
		return
	} else {
		go func(ctx context.Context) {
			if err := httpRouterServer.Listen(":" + deps.HttpRouterPort); err != nil {
				log.Fatalf("httprouter server: %v", err)
			}
		}(ctx)

		go func(ctx context.Context) {
			if err := webSocketServer.Listen(":" + deps.WebsocketPort); err != nil {
				log.Fatalf("websocket server: %v", err)
			}
		}(ctx)
	}

	if err := httpRouter.Init(ctx); err != nil {
		return
	}
	if err := webSocket.Init(ctx); err != nil {
		return
	}

	<-ctx.Done()
	log.Println("shutting down...")
}
