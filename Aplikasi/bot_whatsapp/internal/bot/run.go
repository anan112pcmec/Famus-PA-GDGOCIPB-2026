package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/cache"
)

func (b *Bot) Run(ctx context.Context) context.CancelFunc {
	botContext, cancel := context.WithCancel(ctx)
	go b.Process(botContext)
	return cancel
}

// Run akan memaintain seluruh fungsi fungsi background dari bot
func (b *Bot) Process(ctx context.Context) {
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

	b.Pair(ctx)
	b.BackgroundProcess(ctx) // Menjalankan Background Proses
	go b.Handler(ctx)        //  Menjalankan Handler

	if allChatEntites, err := b.GetAllChatting(ctx); err == nil {
		for _, ce := range allChatEntites {
			if _, ok := cacheData.GetChatEntities()[*ce.WaJid]; !ok {
				b.AppendTOCContact(ctx, &ce)
			}
		}
	}

	_ = <-ctx.Done()

	b.Unpair()
}
