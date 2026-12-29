package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/cache"

)

func (b *Bot) Run(ctx context.Context) context.CancelFunc {
	botContext, cancel := context.WithCancel(ctx)
	go b.Process(botContext, cancel)
	fmt.Println("WWW, Run Berhasil")
	return cancel
}

// Run akan memaintain seluruh fungsi fungsi background dari bot
func (b *Bot) Process(ctx context.Context, cancel context.CancelFunc) {
	cacheData, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK || cacheData == nil {
		log.Printf("[Bot.Run] gagal mengambil user data dari cache (user_id=%s, status=%d)", b.UserId, status)
		return
	}
	if cacheData.Users == nil || cacheData.Users.ID == uuid.Nil || cacheData.Users.Email == nil || strings.TrimSpace(*cacheData.Users.Email) == "" || cacheData.Users.PasswordHash == nil || strings.TrimSpace(*cacheData.Users.PasswordHash) == "" || cacheData.Users.PhoneNumber == nil || strings.TrimSpace(*cacheData.Users.PhoneNumber) == "" {
		fmt.Println("Data Users Kosong Menjalankan bot dibatalkan")
		return
	}

	if err := cacheData.Settings.Validation(); err != nil {
		fmt.Println("Error: ", err)
	}

	if err := cacheData.ConstraintPrompt.Validation(); err != nil {
		fmt.Println("Error: ", err)
	}

	if err := cacheData.AICredential.Validation(); err != nil {
		fmt.Println("Error", err)
	}

	if err := cacheData.ModelPreference.Validation(); err != nil {
		fmt.Println("Error", err)
	}

	ws := cacheData.GetWebSocketConnection()

	b.Pair(ctx, cancel, ws)
	b.BackgroundProcess(ctx) // Menjalankan Background Proses
	go b.Handler(ctx)        //  Menjalankan Handler
	time.Sleep(10 * time.Second)

	fmt.Println("WWW, Process Berhasil")

	allChatEntites, err := b.GetAllChatting(ctx)
	if err != nil {
		log.Printf("[Bot.Pair] FAIL: GetAllChatting error user_id=%s err=%v", b.UserId, err)
	}

	if len(allChatEntites) != 0 {
		log.Printf("[Bot.Pair] OK: GetAllChatting berhasil user_id=%s total=%d", b.UserId, len(allChatEntites))
		existingEntities := cacheData.GetChatEntities()
		for _, ce := range allChatEntites {
			if ce.WaJid == nil {
				log.Printf("[Bot.Pair] SKIP: ChatEntity WaJid nil user_id=%s", b.UserId)
				continue
			}
			jid := *ce.WaJid
			if _, ok := existingEntities[jid]; !ok {
				log.Printf("[Bot.Pair] Menambahkan contact baru ke TOC user_id=%s jid=%s", b.UserId, jid)
				b.AppendTOCContact(ctx, &ce)
			}
		}
	}

	du, sdu := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if sdu != http.StatusOK {
		fmt.Println("Gagal mengambil data user terbaru untuk repair")
		return
	} else {
		fmt.Println("Brasil Cok Yahah")
	}

	koneksi := du.GetWebSocketConnection()

	_ = <-ctx.Done()

	defer b.Unpair(koneksi)
}
