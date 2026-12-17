package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.mau.fi/whatsmeow/types/events"

	"Murot-pa/bot-whatsapp/internal/config"
	"Murot-pa/bot-whatsapp/internal/processor"
	"Murot-pa/bot-whatsapp/internal/server"
	"Murot-pa/bot-whatsapp/internal/whatsapp"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	proc := processor.New(cfg.ProcessorURL, cfg.InternalToken)

	wa, err := whatsapp.New(ctx, cfg.DatabaseURL, func(ctx context.Context, evt *events.Message) {
		// TODO: cek excluded contacts/groups, klasifikasi awal, handle foto transaksi, idle persona, dll.
		msg := processor.IncomingMessage{
			ID:        evt.Info.ID,
			Chat:      evt.Info.Chat.String(),
			Sender:    evt.Info.Sender.String(),
			IsGroup:   evt.Info.IsGroup,
			FromMe:    evt.Info.IsFromMe,
			Text:      evt.Message.GetConversation(),
			Timestamp: evt.Info.Timestamp,
		}
		if err := proc.SendMessage(ctx, msg); err != nil {
			log.Printf("forward ke processor gagal: %v", err)
		}
	})
	if err != nil {
		log.Fatalf("init whatsapp: %v", err)
	}
	if err := wa.Start(); err != nil {
		log.Fatalf("start whatsapp: %v", err)
	}
	defer wa.Close()

	srv := server.New(wa, cfg.InternalToken)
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
