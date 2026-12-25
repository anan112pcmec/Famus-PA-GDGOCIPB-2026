package bot

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"Murot-pa/bot-whatsapp/internal/cache"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) watchTOCContactQueue(ctx context.Context) {
	if b == nil || b.ContactOnlyMessage == nil {
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case qc, ok := <-b.ContactOnlyMessage:
			if !ok || qc == nil {
				continue
			}

			qc.Mutex.Lock()
			wait := qc.MaxWait
			qc.Mutex.Unlock()

			if wait <= 0 {
				wait = time.Second
			}

			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}

			b.Mutex.Lock()
			qc.Mutex.Lock()
			buff := qc.BuffContact
			qc.BuffContact = nil
			if b.TOCReferenceRN == qc {
				b.TOCReferenceRN = nil
			}
			qc.Mutex.Unlock()
			b.Mutex.Unlock()

			if len(buff) == 0 {
				continue
			}

			u, stat := cache.GlobalUsersDataCache.GetData(b.UserId.String())
			if stat != http.StatusOK || u == nil {
				continue
			}

			userModelPref := u.GetModelPreference()
			userAiCred := u.GetAICredential()
			userConstraintPrompt := u.GetConstraintPrompt()
			if userModelPref == nil || userModelPref.ContactAnalyze == nil || strings.TrimSpace(*userModelPref.ContactAnalyze) == "" {
				continue
			}
			if userAiCred == nil || userAiCred.GeminiAPIKeyEnc == nil || strings.TrimSpace(*userAiCred.GeminiAPIKeyEnc) == "" {
				continue
			}

			var relationPref string
			if userConstraintPrompt != nil && userConstraintPrompt.RelationPrompt != nil {
				relationPref = *userConstraintPrompt.RelationPrompt
			}

			req := TranslateMultipleChatEntitiesToRequestContact(buff)
			if len(req) == 0 {
				continue
			}

			aiResps := AskAIContactClassification(
				*userAiCred.GeminiAPIKeyEnc,
				GetContactClassificationPrompt(ContactClassificationPrompt{
					RelationPreference: relationPref,
				}),
				*userModelPref.ContactAnalye,
				req,
			)
			if len(aiResps) == 0 {
				continue
			}

			updated := MergeMultipleResponseContactToChatEntities(buff, aiResps)
			if updated == 0 {
				continue
			}

			for _, pc := range buff {
				if pc == nil {
					continue
				}
				go func(c context.Context, contact *pg_models.ChatEntities) {
					if contact.Post(c) != http.StatusOK {
						fmt.Println("Gagal memasukan data kontak")
						return
					}
				}(ctx, pc)
			}
		}
	}
}
