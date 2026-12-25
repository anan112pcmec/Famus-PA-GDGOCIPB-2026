package bot

import (
	"context"
	"net/http"

	"Murot-pa/bot-whatsapp/internal/cache"
)

// Run akan memaintain seluruh fungsi fungsi background dari bot
func (b *Bot) Run(ctx context.Context) {
	cacheData, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK {
		// Tambahin Log
		return
	}
	if allChatEntites, err := b.GetAllChatting(ctx); err == nil {
		for _, ce := range allChatEntites {
			if _, ok := cacheData.GetChatEntities()[*ce.WaJid]; !ok {
				if ce.Post() != http.StatusOK {

				}
			}
		}
	}

	go b.Handler(ctx)
}
