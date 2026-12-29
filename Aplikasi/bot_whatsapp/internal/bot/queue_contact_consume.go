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
		log.Printf("[Bot.watchTOCContactQueue] SKIP: bot atau ContactOnlyMessage nil (b_nil=%v ch_nil=%v)", b == nil, b == nil || b.ContactOnlyMessage == nil)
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
				log.Printf("[Bot.watchTOCContactQueue] SKIP: queue yang diterima nil atau tipe tidak valid user_id=%s", userID)
				continue
			}

			qc.Mutex.Lock()
			wait := qc.MaxWait
			initLen := len(qc.BuffContact)
			maxLen := qc.MaxBatchSize
			qc.Mutex.Unlock()

			if wait <= 0 {
				log.Printf("[Bot.watchTOCContactQueue] MaxWait <= 0 (%s), fallback ke 1s user_id=%s", wait, userID)
				wait = time.Second
			}

			active = qc
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
			log.Printf("[Bot.watchTOCContactQueue] [1/7] Queue dimulai user_id=%s init_len=%d/%d wait=%s pending=%d", userID, initLen, maxLen, wait, contactQueue.Len())
		}
	}

	log.Printf("[Bot.watchTOCContactQueue] START worker user_id=%s ch_cap=%d", userID, cap(inCh))

	for {
		if inCh == nil && active == nil && contactQueue.Len() == 0 {
			log.Printf("[Bot.watchTOCContactQueue] STOP: channel ContactOnlyMessage ditutup dan antrean kosong user_id=%s", userID)
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			log.Printf("[Bot.watchTOCContactQueue] STOP: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
			return

		case qc, ok := <-inCh:
			if !ok {
				log.Printf("[Bot.watchTOCContactQueue] Channel ContactOnlyMessage ditutup, menghabiskan sisa antrean user_id=%s pending=%d", userID, contactQueue.Len())
				inCh = nil
				continue
			}
			if qc == nil {
				log.Printf("[Bot.watchTOCContactQueue] SKIP: queue yang diterima nil user_id=%s", userID)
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

			log.Printf("[Bot.watchTOCContactQueue] [1/7] OK: timer selesai user_id=%s dur=%s", userID, time.Since(startedAt))
			log.Printf("[Bot.watchTOCContactQueue] [2/7] Mengambil buffer & melepas referensi queue user_id=%s", userID)

			b.Mutex.Lock()
			current.Mutex.Lock()
			buff := current.BuffContact
			current.BuffContact = nil
			clearedRef := false
			if b.TOCReferenceRN == current {
				b.TOCReferenceRN = nil
				clearedRef = true
			}
			current.Mutex.Unlock()
			b.Mutex.Unlock()

			log.Printf("[Bot.watchTOCContactQueue] [2/7] OK: buffer diambil user_id=%s buff_len=%d cleared_ref=%v", userID, len(buff), clearedRef)
			if len(buff) == 0 {
				log.Printf("[Bot.watchTOCContactQueue] [2/7] SKIP: buffer kosong user_id=%s dur=%s", userID, time.Since(startedAt))
				startNext()
				continue
			}

			contactPrompt := b.GetPromptContactClassification()
			startNext()

			go func(workerCtx context.Context, uid string, prompt string, batch []*pg_models.ChatEntities, startedAt time.Time) {
				log.Printf("[Bot.watchTOCContactQueue] [3/7] Mengambil GlobalUsersDataCache user_id=%s buff_len=%d", uid, len(batch))
				u, stat := cache.GlobalUsersDataCache.GetData(uid)
				if stat != http.StatusOK || u == nil {
					log.Printf("[Bot.watchTOCContactQueue] [3/7] SKIP: gagal ambil cache user user_id=%s status=%d u_nil=%v dur=%s", uid, stat, u == nil, time.Since(startedAt))
					return
				}
				log.Printf("[Bot.watchTOCContactQueue] [3/7] OK: cache user ditemukan user_id=%s status=%d", uid, stat)

				userModelPref := u.GetModelPreference()
				userAiCred := u.GetAICredential()
				if userModelPref == nil || userModelPref.ContactAnalyze == nil || strings.TrimSpace(*userModelPref.ContactAnalyze) == "" {
					log.Printf("[Bot.watchTOCContactQueue] [3/7] SKIP: ContactAnalyze kosong/nil user_id=%s pref_nil=%v contact_analyze_nil=%v", uid, userModelPref == nil, userModelPref == nil || userModelPref.ContactAnalyze == nil)
					return
				}
				if userAiCred == nil || userAiCred.GeminiAPIKeyEnc == nil || strings.TrimSpace(*userAiCred.GeminiAPIKeyEnc) == "" {
					log.Printf("[Bot.watchTOCContactQueue] [3/7] SKIP: GeminiAPIKeyEnc kosong/nil user_id=%s cred_nil=%v key_nil=%v", uid, userAiCred == nil, userAiCred == nil || userAiCred.GeminiAPIKeyEnc == nil)
					return
				}
				respondModel := "<nil>"
				if userModelPref.RespondChat != nil {
					respondModel = *userModelPref.RespondChat
				}
				log.Printf("[Bot.watchTOCContactQueue] [3/7] OK: pref & credential valid user_id=%s contact_analyze=%s respond_chat=%s", uid, *userModelPref.ContactAnalyze, respondModel)

				log.Printf("[Bot.watchTOCContactQueue] [4/7] Translating chat entities ke request contact user_id=%s buff_len=%d", uid, len(batch))
				req := TranslateMultipleChatEntitiesToRequestContact(batch)
				if len(req) == 0 {
					log.Printf("[Bot.watchTOCContactQueue] [4/7] SKIP: hasil translasi req kosong user_id=%s dur=%s", uid, time.Since(startedAt))
					return
				}
				log.Printf("[Bot.watchTOCContactQueue] [4/7] OK: req siap dikirim ke AI user_id=%s req_len=%d", uid, len(req))

				log.Printf("[Bot.watchTOCContactQueue] [5/7] Memanggil AskAIContactClassification user_id=%s model=%s req_len=%d", uid, *userModelPref.ContactAnalyze, len(req))
				aiStart := time.Now()
				aiResps := AskAIContactClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.ContactAnalyze,
					req,
				)
				if len(aiResps) == 0 {
					log.Printf("[Bot.watchTOCContactQueue] [5/7] REQUEUE: respons AI kosong, memasukkan ulang ke AppendTOCContact user_id=%s batch_len=%d ai_dur=%s total_dur=%s", uid, len(batch), time.Since(aiStart), time.Since(startedAt))
					requeued := 0
					for _, pc := range batch {
						if pc == nil {
							continue
						}
						b.AppendTOCContact(workerCtx, pc)
						requeued++
					}
					log.Printf("[Bot.watchTOCContactQueue] [5/7] REQUEUE selesai user_id=%s requeued=%d/%d", uid, requeued, len(batch))
					return
				}
				log.Printf("[Bot.watchTOCContactQueue] [5/7] OK: respons AI diterima user_id=%s resp_len=%d ai_dur=%s", uid, len(aiResps), time.Since(aiStart))

				log.Printf("[Bot.watchTOCContactQueue] [6/7] Merge respons AI ke buff ChatEntities user_id=%s buff_len=%d resp_len=%d", uid, len(batch), len(aiResps))
				updated := MergeMultipleResponseContactToChatEntities(batch, aiResps)
				if updated == 0 {
					log.Printf("[Bot.watchTOCContactQueue] [6/7] SKIP: tidak ada entity yang ter-update user_id=%s dur=%s", uid, time.Since(startedAt))
					return
				}
				log.Printf("[Bot.watchTOCContactQueue] [6/7] OK: merge selesai user_id=%s updated=%d/%d", uid, updated, len(batch))

				log.Printf("[Bot.watchTOCContactQueue] [7/7] Mengirim Post kontak secara async user_id=%s total=%d", uid, len(batch))
				dispatched := 0
				for _, pc := range batch {
					if pc == nil {
						log.Printf("[Bot.watchTOCContactQueue] [7/7] SKIP: entity pc nil user_id=%s", uid)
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
						log.Printf("[Bot.watchTOCContactQueue] [7/7] OK Post kontak user_id=%s jid=%s status=%d dur=%s", innerUID, contactJID, status, time.Since(postStart))
					}(workerCtx, uid, pc, jid)
				}
				log.Printf("[Bot.watchTOCContactQueue] END batch user_id=%s dispatched=%d/%d dur=%s", uid, dispatched, len(batch), time.Since(startedAt))
			}(ctx, userID, contactPrompt, buff, startedAt)
		}
	}
}
