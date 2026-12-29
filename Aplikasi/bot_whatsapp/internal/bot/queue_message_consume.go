package bot

import (
	"bytes"
	"container/list"
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"Murot-pa/bot-whatsapp/internal/cache"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	mIO_models "Murot-pa/bot-whatsapp/internal/storage/minio/models"
)

func (b *Bot) watchTOMMMessageQueue(ctx context.Context) {
	if b == nil || b.TextOnlyMessage == nil {
		return
	}

	userID := b.UserId.String()
	messageQueue := list.New()
	inCh := b.TextOnlyMessage

	var activeFlush func() []*ms_models.Message
	var timer *time.Timer
	var timerC <-chan time.Time
	var batchStart time.Time

	startNext := func() {
		for activeFlush == nil && messageQueue.Len() > 0 {
			elem := messageQueue.Front()
			messageQueue.Remove(elem)

			entry, ok := elem.Value.(func() (time.Duration, func() []*ms_models.Message))
			if !ok || entry == nil {
				continue
			}

			wait, flush := entry()
			activeFlush = flush
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
		}
	}

	for {
		if inCh == nil && activeFlush == nil && messageQueue.Len() == 0 {
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return

		case qm, ok := <-inCh:
			if !ok {
				inCh = nil
				continue
			}
			if qm == nil {
				continue
			}

			currentQM := qm
			messageQueue.PushBack(func() (time.Duration, func() []*ms_models.Message) {
				currentQM.Mutex.Lock()
				wait := currentQM.MaxWait
				currentQM.Mutex.Unlock()

				if wait <= 0 {
					wait = time.Second
				}

				return wait, func() []*ms_models.Message {
					b.Mutex.Lock()
					currentQM.Mutex.Lock()
					var buff []*ms_models.Message = currentQM.BuffMessage
					currentQM.BuffMessage = nil
					if b.TOMReferenceRN == currentQM {
						b.TOMReferenceRN = nil
					}
					currentQM.Mutex.Unlock()
					b.Mutex.Unlock()

					return buff
				}
			})

			if activeFlush == nil {
				startNext()
			}

		case <-timerC:
			flush := activeFlush
			startedAt := batchStart
			activeFlush = nil
			timer = nil
			timerC = nil

			if flush == nil {
				startNext()
				continue
			}

			buff := flush()
			if len(buff) == 0 {
				startNext()
				continue
			}

			classificationPrompt := b.GetClassificationPrompt()
			startNext()

			go func(workerCtx context.Context, bot *Bot, uid string, prompt string, batch []*ms_models.Message, startedAt time.Time) {
				u, stat := cache.GlobalUsersDataCache.GetData(uid)
				if stat != http.StatusOK || u == nil {
					return
				}

				userModelPref := u.GetModelPreference()
				userAiCred := u.GetAICredential()
				if userModelPref == nil || userModelPref.TextAnalyze == nil || strings.TrimSpace(*userModelPref.TextAnalyze) == "" {
					return
				}

				req := TranslateMultipleMessageToRequestClassification(batch)
				aiStart := time.Now()
				aiResps := AskAIMessageClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.TextAnalyze,
					req)

				if len(aiResps) == 0 {
					log.Printf("[Bot.watchTOMMMessageQueue] REQUEUE: respons AI kosong, memasukkan ulang ke AppendTOMMessage user_id=%s batch_len=%d ai_dur=%s total_dur=%s", uid, len(batch), time.Since(aiStart), time.Since(startedAt))
					for _, pm := range batch {
						if pm == nil {
							continue
						}
						bot.AppendTOMMessage(workerCtx, pm)
					}
					return
				}

				MergeMultipleResponseToMessageAndCreateTransaction(workerCtx, aiResps, batch)

				for _, pm := range batch {
					if pm == nil {
						continue
					}
					if pm.ChatType == nil || pm.Urgency == nil {
						b.AppendMessage(ctx, pm)
						continue
					}

					if strings.TrimSpace(*pm.ChatType) == "" || strings.TrimSpace(*pm.Urgency) == "" {
						b.AppendMessage(ctx, pm)
						continue
					}
					go func(c context.Context, innerUID string, m *ms_models.Message) {
						postStart := time.Now()
						action := "Post"
						status := 0
						if m.EditedAt != nil && strings.TrimSpace(*m.EditedAt) != "" {
							action = "Patch"
							status = m.Patch(c)
						} else {
							status = m.Post(c)
						}
						if status != http.StatusOK {
							log.Printf("[Bot.watchTOMMMessageQueue] FAIL %s pesan user_id=%s status=%d dur=%s", action, innerUID, status, time.Since(postStart))
							return
						}

						if m.HasMedia != nil && *m.HasMedia && m.Media != nil && len(*m.Media) > 0 {
							media := (*m.Media)[0]
							mD := mIO_models.Media{
								UserId:    m.UserID,
								Category:  media.Category,
								MessageId: m.WAMessageID,
								Extension: media.Extension,
							}

							if status := mD.Post(c); status != http.StatusOK {
								return
							}

							if mD.PresignedPutUrl != nil && *mD.PresignedPutUrl != "" && len(media.BufferMedia) > 0 {
								reqPut, err := http.NewRequestWithContext(c, http.MethodPut, *mD.PresignedPutUrl, bytes.NewReader(media.BufferMedia))
								if err != nil {
									return
								}
								if media.MimeType != nil && *media.MimeType != "" {
									reqPut.Header.Set("Content-Type", *media.MimeType)
								}
								respPut, err := http.DefaultClient.Do(reqPut)
								if err != nil {
									return
								}
								respPut.Body.Close()
								if respPut.StatusCode < http.StatusOK || respPut.StatusCode >= http.StatusMultipleChoices {
									return
								}
							}
						}
					}(workerCtx, uid, pm)
				}
				log.Printf("[Bot.watchTOMMMessageQueue] END batch user_id=%s buff_len=%d dur=%s", uid, len(batch), time.Since(startedAt))
			}(ctx, b, userID, classificationPrompt, buff, startedAt)
		}
	}
} // LOCK

func (b *Bot) watchTWMMessageQueue(ctx context.Context) {
	if b == nil || b.TextWithMediaMessage == nil {
		return
	}

	userID := b.UserId.String()
	messageQueue := list.New()
	inCh := b.TextWithMediaMessage

	var activeFlush func() []*ms_models.Message
	var timer *time.Timer
	var timerC <-chan time.Time
	var batchStart time.Time

	startNext := func() {
		for activeFlush == nil && messageQueue.Len() > 0 {
			elem := messageQueue.Front()
			messageQueue.Remove(elem)

			entry, ok := elem.Value.(func() (time.Duration, func() []*ms_models.Message))
			if !ok || entry == nil {
				continue
			}

			wait, flush := entry()
			activeFlush = flush
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
		}
	}

	for {
		if inCh == nil && activeFlush == nil && messageQueue.Len() == 0 {
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return

		case qm, ok := <-inCh:
			if !ok {
				inCh = nil
				continue
			}
			if qm == nil {
				continue
			}

			currentQM := qm
			messageQueue.PushBack(func() (time.Duration, func() []*ms_models.Message) {
				currentQM.Mutex.Lock()
				wait := currentQM.MaxWait
				currentQM.Mutex.Unlock()

				if wait <= 0 {
					wait = time.Second
				}

				return wait, func() []*ms_models.Message {
					b.Mutex.Lock()
					currentQM.Mutex.Lock()
					var buff []*ms_models.Message = currentQM.BuffMessage
					currentQM.BuffMessage = nil
					if b.TWMReferenceRN == currentQM {
						b.TWMReferenceRN = nil
					}
					currentQM.Mutex.Unlock()
					b.Mutex.Unlock()

					return buff
				}
			})

			if activeFlush == nil {
				startNext()
			}

		case <-timerC:
			flush := activeFlush
			startedAt := batchStart
			activeFlush = nil
			timer = nil
			timerC = nil

			if flush == nil {
				startNext()
				continue
			}

			buff := flush()
			if len(buff) == 0 {
				startNext()
				continue
			}

			classificationPrompt := b.GetClassificationPrompt()
			startNext()

			go func(workerCtx context.Context, bot *Bot, uid string, prompt string, batch []*ms_models.Message, startedAt time.Time) {
				u, stat := cache.GlobalUsersDataCache.GetData(uid)
				if stat != http.StatusOK || u == nil {
					return
				}

				userModelPref := u.GetModelPreference()
				userAiCred := u.GetAICredential()

				if userModelPref == nil || userModelPref.MediaAnalyze == nil || strings.TrimSpace(*userModelPref.MediaAnalyze) == "" {
					return
				}

				req := TranslateMultipleMessageToRequestClassification(batch)
				aiStart := time.Now()
				aiResps := AskAIMessageClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.MediaAnalyze,
					req)

				if len(aiResps) == 0 {
					log.Printf("[Bot.watchTWMMessageQueue] REQUEUE: respons AI kosong, memasukkan ulang ke AppendTWMMessage user_id=%s batch_len=%d ai_dur=%s total_dur=%s", uid, len(batch), time.Since(aiStart), time.Since(startedAt))
					for _, pm := range batch {
						if pm == nil {
							continue
						}
						bot.AppendTWMMessage(workerCtx, pm)
					}
					return
				}

				MergeMultipleResponseToMessageAndCreateTransaction(workerCtx, aiResps, batch)

				for _, pm := range batch {
					if pm == nil {
						continue
					}
					if pm.ChatType == nil || pm.Urgency == nil {
						b.AppendMessage(ctx, pm)
						continue
					}

					if strings.TrimSpace(*pm.ChatType) == "" || strings.TrimSpace(*pm.Urgency) == "" {
						b.AppendMessage(ctx, pm)
						continue
					}

					go func(c context.Context, innerUID string, m *ms_models.Message) {
						postStart := time.Now()
						action := "Post"
						status := 0
						if m.EditedAt != nil && strings.TrimSpace(*m.EditedAt) != "" {
							action = "Patch"
							status = m.Patch(c)
						} else {
							status = m.Post(c)
						}
						if status != http.StatusOK {
							log.Printf("[Bot.watchTWMMessageQueue] FAIL %s pesan user_id=%s status=%d dur=%s", action, innerUID, status, time.Since(postStart))
							return
						}

						if m.HasMedia != nil && *m.HasMedia && m.Media != nil && len(*m.Media) > 0 {
							media := (*m.Media)[0]
							mD := mIO_models.Media{
								UserId:    m.UserID,
								Category:  media.Category,
								MessageId: m.WAMessageID,
								Extension: media.Extension,
							}

							if status := mD.Post(c); status != http.StatusOK {
								return
							}

							if mD.PresignedPutUrl != nil && *mD.PresignedPutUrl != "" && len(media.BufferMedia) > 0 {
								reqPut, err := http.NewRequestWithContext(c, http.MethodPut, *mD.PresignedPutUrl, bytes.NewReader(media.BufferMedia))
								if err != nil {
									return
								}
								if media.MimeType != nil && *media.MimeType != "" {
									reqPut.Header.Set("Content-Type", *media.MimeType)
								}
								respPut, err := http.DefaultClient.Do(reqPut)
								if err != nil {
									return
								}
								respPut.Body.Close()
								if respPut.StatusCode < http.StatusOK || respPut.StatusCode >= http.StatusMultipleChoices {
									return
								}
							}
						}
					}(workerCtx, uid, pm)
				}
				log.Printf("[Bot.watchTWMMessageQueue] END batch user_id=%s buff_len=%d dur=%s", uid, len(batch), time.Since(startedAt))
			}(ctx, b, userID, classificationPrompt, buff, startedAt)
		}
	}
} // LOCK

func (b *Bot) watchRespondChatQueue(ctx context.Context) {
	if b == nil || b.RespondChat == nil {
		return
	}

	userID := b.UserId.String()
	messageQueue := list.New()
	inCh := b.RespondChat

	var activeFlush func() []*ms_models.Message
	var timer *time.Timer
	var timerC <-chan time.Time
	var batchStart time.Time

	startNext := func() {
		for activeFlush == nil && messageQueue.Len() > 0 {
			elem := messageQueue.Front()
			messageQueue.Remove(elem)

			entry, ok := elem.Value.(func() (time.Duration, func() []*ms_models.Message))
			if !ok || entry == nil {
				continue
			}

			wait, flush := entry()
			activeFlush = flush
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
		}
	}

	for {
		if inCh == nil && activeFlush == nil && messageQueue.Len() == 0 {
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return

		case qm, ok := <-inCh:
			if !ok {
				inCh = nil
				continue
			}
			if qm == nil {
				continue
			}

			currentQM := qm
			messageQueue.PushBack(func() (time.Duration, func() []*ms_models.Message) {
				currentQM.Mutex.Lock()
				wait := currentQM.MaxWait
				currentQM.Mutex.Unlock()

				if wait <= 0 {
					wait = time.Second
				}

				return wait, func() []*ms_models.Message {
					b.Mutex.Lock()
					currentQM.Mutex.Lock()
					var buff []*ms_models.Message = currentQM.BuffMessage

					currentQM.BuffMessage = nil
					if b.RCReferenceRN == currentQM {
						b.RCReferenceRN = nil
					}

					currentQM.Mutex.Unlock()
					b.Mutex.Unlock()

					return buff
				}
			})

			if activeFlush == nil {
				startNext()
			}

		case <-timerC:
			flush := activeFlush
			startedAt := batchStart
			activeFlush = nil
			timer = nil
			timerC = nil

			if flush == nil {
				startNext()
				continue
			}

			buff := flush()
			if len(buff) == 0 {
				startNext()
				continue
			}

			personaPrompt := b.GetPersonaPrompt()
			startNext()

			go func(workerCtx context.Context, bot *Bot, uid string, prompt string, batch []*ms_models.Message, startedAt time.Time) {
				u, stat := cache.GlobalUsersDataCache.GetData(uid)
				if stat != http.StatusOK || u == nil {
					log.Printf("[Bot.watchRespondChatQueue] SKIP: gagal ambil cache user user_id=%s status=%d u_nil=%v dur=%s", uid, stat, u == nil, time.Since(startedAt))
					return
				}

				userModelPref := u.GetModelPreference()
				userAiCred := u.GetAICredential()

				if userModelPref == nil || userModelPref.RespondChat == nil || strings.TrimSpace(*userModelPref.RespondChat) == "" {
					return
				}

				reqAnswer := TranslateMultipleMessageToRequestAnswer(batch)
				aiStart := time.Now()
				resp := AskAIMessageAnswer(workerCtx, *userAiCred.GeminiAPIKeyEnc, prompt, *userModelPref.RespondChat, reqAnswer)
				if len(resp) == 0 {
					log.Printf("[Bot.watchRespondChatQueue] REQUEUE: respons AI kosong/nil, memasukkan ulang ke AppendRespondChat user_id=%s batch_len=%d ai_dur=%s dur=%s", uid, len(batch), time.Since(aiStart), time.Since(startedAt))
					for _, pm := range batch {
						if pm == nil {
							continue
						}
						bot.AppendRespondChat(workerCtx, pm)
					}
					return
				}

				sent := 0
				for _, r := range resp {
					if !r.DidAnswer {
						continue
					}
					bot.SendMessageTo(r.JID, r.Text)
					sent++
				}
				log.Printf("[Bot.watchRespondChatQueue] END batch user_id=%s sent=%d/%d dur=%s", uid, sent, len(resp), time.Since(startedAt))
			}(ctx, b, userID, personaPrompt, buff, startedAt)
		}
	}
} // LOCK
