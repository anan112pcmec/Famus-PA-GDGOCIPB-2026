package bot

import (
	"container/list"
	"context"
	"log"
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

	userID := b.UserId.String()
	contactQueue := list.New()
	inCh := b.ContactOnlyMessage

	var active *QueueTOCContact
	var timer *time.Timer
	var timerC <-chan time.Time
	var batchStart time.Time

	startNext := func() {
		for active == nil && contactQueue.Len() > 0 {
			elem := contactQueue.Front()
			contactQueue.Remove(elem)

			qc, ok := elem.Value.(*QueueTOCContact)
			if !ok || qc == nil {
				continue
			}

			qc.Mutex.Lock()
			wait := qc.MaxWait
			qc.Mutex.Unlock()

			if wait <= 0 {
				wait = time.Second
			}

			active = qc
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
		}
	}

	for {
		if inCh == nil && active == nil && contactQueue.Len() == 0 {
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return

		case qc, ok := <-inCh:
			if !ok {
				inCh = nil
				continue
			}
			if qc == nil {
				continue
			}
			contactQueue.PushBack(qc)
			if active == nil {
				startNext()
			}

		case <-timerC:
			current := active
			startedAt := batchStart
			active = nil
			timer = nil
			timerC = nil

			if current == nil {
				startNext()
				continue
			}

			b.Mutex.Lock()
			current.Mutex.Lock()
			buff := current.BuffContact
			current.BuffContact = nil
			if b.TOCReferenceRN == current {
				b.TOCReferenceRN = nil
			}
			current.Mutex.Unlock()
			b.Mutex.Unlock()

			if len(buff) == 0 {
				startNext()
				continue
			}

			contactPrompt := b.GetPromptContactClassification()
			startNext()

			go func(workerCtx context.Context, uid string, prompt string, batch []*pg_models.ChatEntities, startedAt time.Time) {
				u, stat := cache.GlobalUsersDataCache.GetData(uid)
				if stat != http.StatusOK || u == nil {
					return
				}

				userModelPref := u.GetModelPreference()
				userAiCred := u.GetAICredential()
				if userModelPref == nil || userModelPref.ContactAnalyze == nil || strings.TrimSpace(*userModelPref.ContactAnalyze) == "" {
					return
				}
				if userAiCred == nil || userAiCred.GeminiAPIKeyEnc == nil || strings.TrimSpace(*userAiCred.GeminiAPIKeyEnc) == "" {
					return
				}

				req := TranslateMultipleChatEntitiesToRequestContact(batch)
				if len(req) == 0 {
					return
				}

				aiStart := time.Now()
				aiResps := AskAIContactClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.ContactAnalyze,
					req,
				)

				if len(aiResps) != len(batch) {
					log.Printf("[Bot.watchTOCContactQueue] [5/7] REQUEUE: respons AI tidak sesuai, memasukkan ulang ke AppendTOCContact user_id=%s batch_len=%d resp_len=%d ai_dur=%s total_dur=%s", uid, len(batch), len(aiResps), time.Since(aiStart), time.Since(startedAt))
					for _, pc := range batch {
						if pc == nil {
							continue
						}
						b.AppendTOCContact(workerCtx, pc)
					}
					return
				}

				MergeMultipleResponseContactToChatEntities(batch, aiResps)

				dispatched := 0
				for _, pc := range batch {
					if pc == nil {
						continue
					}
					if pc.Relation == nil {
						b.AppendTOCContact(ctx, pc)
						continue
					}

					if strings.TrimSpace(*pc.Relation) == "" {
						b.AppendTOCContact(ctx, pc)
						continue
					}

					dispatched++
					jid := "<nil>"
					if pc.WaJid != nil {
						jid = *pc.WaJid
					}
					go func(c context.Context, innerUID string, contact *pg_models.ChatEntities, contactJID string) {
						postStart := time.Now()
						status := contact.Post(c)
						if status != http.StatusOK {
							log.Printf("[Bot.watchTOCContactQueue] [7/7] FAIL Post kontak user_id=%s jid=%s status=%d dur=%s", innerUID, contactJID, status, time.Since(postStart))
							return
						}
					}(workerCtx, uid, pc, jid)
				}
				log.Printf("[Bot.watchTOCContactQueue] END batch user_id=%s dispatched=%d/%d dur=%s", uid, dispatched, len(batch), time.Since(startedAt))
			}(ctx, userID, contactPrompt, buff, startedAt)
		}
	}
}
