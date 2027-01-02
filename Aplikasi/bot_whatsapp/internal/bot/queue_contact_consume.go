package bot

import (
	"container/list"
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/bot/smart_classification"
	"Murot-pa/bot-whatsapp/internal/cache"
	users_cache "Murot-pa/bot-whatsapp/internal/cache/users"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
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

				aiResps := AskAIContactClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.ContactAnalyze,
					req,
				)

				MergeMultipleResponseContactToChatEntities(batch, aiResps)

				dispatched := 0
				for _, pc := range batch {
					if pc == nil {
						continue
					}

					if pc.Relation == nil || strings.TrimSpace(*pc.Relation) == "" {
						classification := smart_classification.ContactClassificationOutput(pc.DisplayName)
						pc.Relation = &classification
					} //  Fallback kalo ga dapet klasifikasi dari AI

					dispatched++
					jid := "<nil>"
					if pc.WaJid != nil {
						jid = *pc.WaJid
					}
					go func(c context.Context, innerUID string, chat_entities *pg_models.ChatEntities, contactJID string, userData *users_cache.UserData) {
						if chat_entities.ID == uuid.Nil {
							chat_entities.ID = uuid.New()
						}
						cecpy := *chat_entities
						postStart := time.Now()
						status := chat_entities.Post(c)
						if status != http.StatusCreated {
							log.Printf("[Bot.watchTOCContactQueue] [7/7] FAIL Post kontak user_id=%s jid=%s status=%d dur=%s", innerUID, contactJID, status, time.Since(postStart))
							return
						}
						if wsStatus := userData.SendToWebsocket(websocket_event.NewNotificationingRealtimeEvents(websocket_event.NewChatEntities, &cecpy)); wsStatus != http.StatusOK {
							log.Printf("[Bot.watchTOCContactQueue] FAIL SendToWebsocket user_id=%s jid=%s status=%d", innerUID, contactJID, wsStatus)
						}
					}(workerCtx, uid, pc, jid, u)
				}
				log.Printf("[Bot.watchTOCContactQueue] END batch user_id=%s dispatched=%d/%d dur=%s", uid, dispatched, len(batch), time.Since(startedAt))
			}(ctx, userID, contactPrompt, buff, startedAt)
		}
	}
}