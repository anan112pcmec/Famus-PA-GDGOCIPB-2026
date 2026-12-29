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
		log.Printf("[Bot.watchTOMMMessageQueue] SKIP: bot atau TextOnlyMessage nil (b_nil=%v ch_nil=%v)", b == nil, b == nil || b.TextOnlyMessage == nil)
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
				log.Printf("[Bot.watchTOMMMessageQueue] SKIP: entry queue nil atau tidak valid user_id=%s", userID)
				continue
			}

			wait, flush := entry()
			activeFlush = flush
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
		}
	}

	log.Printf("[Bot.watchTOMMMessageQueue] START worker user_id=%s ch_cap=%d", userID, cap(inCh))

	for {
		if inCh == nil && activeFlush == nil && messageQueue.Len() == 0 {
			log.Printf("[Bot.watchTOMMMessageQueue] STOP: channel TextOnlyMessage ditutup dan antrean kosong user_id=%s", userID)
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			log.Printf("[Bot.watchTOMMMessageQueue] STOP: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
			return

		case qm, ok := <-inCh:
			if !ok {
				log.Printf("[Bot.watchTOMMMessageQueue] Channel TextOnlyMessage ditutup, menghabiskan sisa antrean user_id=%s pending=%d", userID, messageQueue.Len())
				inCh = nil
				continue
			}
			if qm == nil {
				log.Printf("[Bot.watchTOMMMessageQueue] SKIP: ok=%v qm_nil=%v user_id=%s", ok, qm == nil, userID)
				continue
			}

			currentQM := qm
			messageQueue.PushBack(func() (time.Duration, func() []*ms_models.Message) {
				currentQM.Mutex.Lock()
				wait := currentQM.MaxWait
				qmLenInit := len(currentQM.BuffMessage)
				currentQM.Mutex.Unlock()

				if wait <= 0 {
					wait = time.Second
				}

				log.Printf("[Bot.watchTOMMMessageQueue] Queue diterima user_id=%s init_len=%d wait=%s pending=%d", userID, qmLenInit, wait, messageQueue.Len())

				return wait, func() []*ms_models.Message {
					b.Mutex.Lock()
					currentQM.Mutex.Lock()
					var buff []*ms_models.Message = currentQM.BuffMessage
					currentQM.BuffMessage = nil
					clearedRef := false
					if b.TOMReferenceRN == currentQM {
						b.TOMReferenceRN = nil
						clearedRef = true
					}
					currentQM.Mutex.Unlock()
					b.Mutex.Unlock()

					log.Printf("[Bot.watchTOMMMessageQueue] Buffer diambil user_id=%s buff_len=%d cleared_ref=%v", userID, len(buff), clearedRef)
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
					log.Printf("[Bot.watchTOMMMessageQueue] SKIP: gagal ambil cache user user_id=%s status=%d u_nil=%v dur=%s", uid, stat, u == nil, time.Since(startedAt))
					return
				}

				userModelPref := u.GetModelPreference()
				userAiCred := u.GetAICredential()
				if userModelPref == nil || userModelPref.TextAnalyze == nil || strings.TrimSpace(*userModelPref.TextAnalyze) == "" {
					log.Printf("[Bot.watchTOMMMessageQueue] SKIP: TextAnalyze kosong/nil user_id=%s", uid)
					return
				}

				req := TranslateMultipleMessageToRequestClassification(batch)
				log.Printf("[Bot.watchTOMMMessageQueue] Memanggil AskAIMessageClassification user_id=%s model=%s req_len=%d", uid, *userModelPref.TextAnalyze, len(req))
				aiStart := time.Now()
				aiResps := AskAIMessageClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.TextAnalyze,
					req)
				log.Printf("[Bot.watchTOMMMessageQueue] AskAIMessageClassification selesai user_id=%s resp_len=%d ai_dur=%s", uid, len(aiResps), time.Since(aiStart))

				if len(aiResps) == 0 {
					log.Printf("[Bot.watchTOMMMessageQueue] REQUEUE: respons AI kosong, memasukkan ulang ke AppendTOMMessage user_id=%s batch_len=%d ai_dur=%s total_dur=%s", uid, len(batch), time.Since(aiStart), time.Since(startedAt))
					requeued := 0
					for _, pm := range batch {
						if pm == nil {
							continue
						}
						bot.AppendTOMMessage(workerCtx, pm)
						requeued++
					}
					log.Printf("[Bot.watchTOMMMessageQueue] REQUEUE selesai user_id=%s requeued=%d/%d", uid, requeued, len(batch))
					return
				}

				err := MergeMultipleResponseToMessageAndCreateTransaction(workerCtx, aiResps, batch)
				if err != nil {
					log.Printf("[Bot.watchTOMMMessageQueue] FAIL: MergeMultipleResponseToMessageAndCreateTransaction user_id=%s dur=%s err=%v", uid, time.Since(startedAt), err)
					return
				}

				for _, pm := range batch {
					if pm == nil {
						continue
					}
					go func(c context.Context, innerUID string, m *ms_models.Message) {
						postStart := time.Now()
						if m.EditedAt != nil && strings.TrimSpace(*m.EditedAt) != "" {
							if status := m.Patch(c); status != http.StatusOK {
								log.Printf("[Bot.watchTOMMMessageQueue] FAIL Patch pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							log.Printf("[Bot.watchTOMMMessageQueue] OK Patch pesan user_id=%s dur=%s", innerUID, time.Since(postStart))
						} else {
							if status := m.Post(c); status != http.StatusOK {
								log.Printf("[Bot.watchTOMMMessageQueue] FAIL Post pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							log.Printf("[Bot.watchTOMMMessageQueue] OK Post pesan user_id=%s dur=%s", innerUID, time.Since(postStart))
						}
						log.Printf("[Bot.watchTOMMMessageQueue] OK Post pesan user_id=%s dur=%s", innerUID, time.Since(postStart))

						if m.HasMedia != nil && *m.HasMedia && m.Media != nil && len(*m.Media) > 0 {
							media := (*m.Media)[0]
							mD := mIO_models.Media{
								UserId:    m.UserID,
								Category:  media.Category,
								MessageId: m.WAMessageID,
								Extension: media.Extension,
							}

							mioStart := time.Now()
							if status := mD.Post(c); status != http.StatusOK {
								log.Printf("[Bot.watchTOMMMessageQueue] FAIL Post mio user_id=%s status=%d dur=%s", innerUID, status, time.Since(mioStart))
								return
							}
							log.Printf("[Bot.watchTOMMMessageQueue] OK Post mio user_id=%s dur=%s", innerUID, time.Since(mioStart))

							if mD.PresignedPutUrl != nil && *mD.PresignedPutUrl != "" && len(media.BufferMedia) > 0 {
								uploadStart := time.Now()
								reqPut, err := http.NewRequestWithContext(c, http.MethodPut, *mD.PresignedPutUrl, bytes.NewReader(media.BufferMedia))
								if err != nil {
									log.Printf("[Bot.watchTOMMMessageQueue] FAIL buat request presigned put user_id=%s err=%v", innerUID, err)
									return
								}
								if media.MimeType != nil && *media.MimeType != "" {
									reqPut.Header.Set("Content-Type", *media.MimeType)
								}
								respPut, err := http.DefaultClient.Do(reqPut)
								if err != nil {
									log.Printf("[Bot.watchTOMMMessageQueue] FAIL upload presigned put user_id=%s dur=%s err=%v", innerUID, time.Since(uploadStart), err)
									return
								}
								respPut.Body.Close()
								if respPut.StatusCode < http.StatusOK || respPut.StatusCode >= http.StatusMultipleChoices {
									log.Printf("[Bot.watchTOMMMessageQueue] FAIL status presigned put tidak ok user_id=%s status=%d dur=%s", innerUID, respPut.StatusCode, time.Since(uploadStart))
									return
								}
								log.Printf("[Bot.watchTOMMMessageQueue] OK upload presigned put user_id=%s status=%d dur=%s", innerUID, respPut.StatusCode, time.Since(uploadStart))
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
		log.Printf("[Bot.watchTWMMessageQueue] SKIP: bot atau TextWithMediaMessage nil (b_nil=%v ch_nil=%v)", b == nil, b == nil || b.TextWithMediaMessage == nil)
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
				log.Printf("[Bot.watchTWMMessageQueue] SKIP: entry queue nil atau tidak valid user_id=%s", userID)
				continue
			}

			wait, flush := entry()
			activeFlush = flush
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
		}
	}

	log.Printf("[Bot.watchTWMMessageQueue] START worker user_id=%s ch_cap=%d", userID, cap(inCh))

	for {
		if inCh == nil && activeFlush == nil && messageQueue.Len() == 0 {
			log.Printf("[Bot.watchTWMMessageQueue] STOP: channel TextWithMediaMessage ditutup dan antrean kosong user_id=%s", userID)
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			log.Printf("[Bot.watchTWMMessageQueue] STOP: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
			return

		case qm, ok := <-inCh:
			if !ok {
				log.Printf("[Bot.watchTWMMessageQueue] Channel TextWithMediaMessage ditutup, menghabiskan sisa antrean user_id=%s pending=%d", userID, messageQueue.Len())
				inCh = nil
				continue
			}
			if qm == nil {
				log.Printf("[Bot.watchTWMMessageQueue] SKIP: ok=%v qm_nil=%v user_id=%s", ok, qm == nil, userID)
				continue
			}

			currentQM := qm
			messageQueue.PushBack(func() (time.Duration, func() []*ms_models.Message) {
				currentQM.Mutex.Lock()
				wait := currentQM.MaxWait
				qmLenInit := len(currentQM.BuffMessage)
				currentQM.Mutex.Unlock()

				if wait <= 0 {
					wait = time.Second
				}

				log.Printf("[Bot.watchTWMMessageQueue] Queue diterima user_id=%s init_len=%d wait=%s pending=%d", userID, qmLenInit, wait, messageQueue.Len())

				return wait, func() []*ms_models.Message {
					b.Mutex.Lock()
					currentQM.Mutex.Lock()
					var buff []*ms_models.Message = currentQM.BuffMessage
					currentQM.BuffMessage = nil
					clearedRef := false
					if b.TWMReferenceRN == currentQM {
						b.TWMReferenceRN = nil
						clearedRef = true
					}
					currentQM.Mutex.Unlock()
					b.Mutex.Unlock()

					log.Printf("[Bot.watchTWMMessageQueue] Buffer diambil user_id=%s buff_len=%d cleared_ref=%v", userID, len(buff), clearedRef)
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
					log.Printf("[Bot.watchTWMMessageQueue] SKIP: gagal ambil cache user user_id=%s status=%d u_nil=%v dur=%s", uid, stat, u == nil, time.Since(startedAt))
					return
				}

				userModelPref := u.GetModelPreference()
				userAiCred := u.GetAICredential()

				if userModelPref == nil || userModelPref.MediaAnalyze == nil || strings.TrimSpace(*userModelPref.MediaAnalyze) == "" {
					log.Printf("[Bot.watchTWMMessageQueue] SKIP: MediaAnalyze kosong/nil user_id=%s", uid)
					return
				}

				req := TranslateMultipleMessageToRequestClassification(batch)
				log.Printf("[Bot.watchTWMMessageQueue] Memanggil AskAIMessageClassification user_id=%s model=%s req_len=%d", uid, *userModelPref.MediaAnalyze, len(req))
				aiStart := time.Now()
				aiResps := AskAIMessageClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.MediaAnalyze,
					req)
				log.Printf("[Bot.watchTWMMessageQueue] AskAIMessageClassification selesai user_id=%s resp_len=%d ai_dur=%s", uid, len(aiResps), time.Since(aiStart))

				if len(aiResps) == 0 {
					log.Printf("[Bot.watchTWMMessageQueue] REQUEUE: respons AI kosong, memasukkan ulang ke AppendTWMMessage user_id=%s batch_len=%d ai_dur=%s total_dur=%s", uid, len(batch), time.Since(aiStart), time.Since(startedAt))
					requeued := 0
					for _, pm := range batch {
						if pm == nil {
							continue
						}
						bot.AppendTWMMessage(workerCtx, pm)
						requeued++
					}
					log.Printf("[Bot.watchTWMMessageQueue] REQUEUE selesai user_id=%s requeued=%d/%d", uid, requeued, len(batch))
					return
				}

				err := MergeMultipleResponseToMessageAndCreateTransaction(workerCtx, aiResps, batch)
				if err != nil {
					log.Printf("[Bot.watchTWMMessageQueue] FAIL: MergeMultipleResponseToMessageAndCreateTransaction user_id=%s dur=%s err=%v", uid, time.Since(startedAt), err)
					return
				}

				for _, pm := range batch {
					if pm == nil {
						continue
					}
					go func(c context.Context, innerUID string, m *ms_models.Message) {
						postStart := time.Now()
						if m.EditedAt != nil && strings.TrimSpace(*m.EditedAt) != "" {
							if status := m.Patch(c); status != http.StatusOK {
								log.Printf("[Bot.watchTOMMMessageQueue] FAIL Patch pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							log.Printf("[Bot.watchTOMMMessageQueue] OK Patch pesan user_id=%s dur=%s", innerUID, time.Since(postStart))
						} else {
							if status := m.Post(c); status != http.StatusOK {
								log.Printf("[Bot.watchTOMMMessageQueue] FAIL Post pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							log.Printf("[Bot.watchTOMMMessageQueue] OK Post pesan user_id=%s dur=%s", innerUID, time.Since(postStart))
						}
						log.Printf("[Bot.watchTWMMessageQueue] OK Post pesan user_id=%s dur=%s", innerUID, time.Since(postStart))

						if m.HasMedia != nil && *m.HasMedia && m.Media != nil && len(*m.Media) > 0 {
							media := (*m.Media)[0]
							mD := mIO_models.Media{
								UserId:    m.UserID,
								Category:  media.Category,
								MessageId: m.WAMessageID,
								Extension: media.Extension,
							}

							mioStart := time.Now()
							if status := mD.Post(c); status != http.StatusOK {
								log.Printf("[Bot.watchTWMMessageQueue] FAIL Post mio user_id=%s status=%d dur=%s", innerUID, status, time.Since(mioStart))
								return
							}
							log.Printf("[Bot.watchTWMMessageQueue] OK Post mio user_id=%s dur=%s", innerUID, time.Since(mioStart))

							if mD.PresignedPutUrl != nil && *mD.PresignedPutUrl != "" && len(media.BufferMedia) > 0 {
								uploadStart := time.Now()
								reqPut, err := http.NewRequestWithContext(c, http.MethodPut, *mD.PresignedPutUrl, bytes.NewReader(media.BufferMedia))
								if err != nil {
									log.Printf("[Bot.watchTWMMessageQueue] FAIL buat request presigned put user_id=%s err=%v", innerUID, err)
									return
								}
								if media.MimeType != nil && *media.MimeType != "" {
									reqPut.Header.Set("Content-Type", *media.MimeType)
								}
								respPut, err := http.DefaultClient.Do(reqPut)
								if err != nil {
									log.Printf("[Bot.watchTWMMessageQueue] FAIL upload presigned put user_id=%s dur=%s err=%v", innerUID, time.Since(uploadStart), err)
									return
								}
								respPut.Body.Close()
								if respPut.StatusCode < http.StatusOK || respPut.StatusCode >= http.StatusMultipleChoices {
									log.Printf("[Bot.watchTWMMessageQueue] FAIL status presigned put tidak ok user_id=%s status=%d dur=%s", innerUID, respPut.StatusCode, time.Since(uploadStart))
									return
								}
								log.Printf("[Bot.watchTWMMessageQueue] OK upload presigned put user_id=%s status=%d dur=%s", innerUID, respPut.StatusCode, time.Since(uploadStart))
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
		log.Printf("[Bot.watchRespondChatQueue] SKIP: bot atau RespondChat nil (b_nil=%v ch_nil=%v)", b == nil, b == nil || b.RespondChat == nil)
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
				log.Printf("[Bot.watchRespondChatQueue] SKIP: entry queue nil atau tidak valid user_id=%s", userID)
				continue
			}

			wait, flush := entry()
			activeFlush = flush
			batchStart = time.Now()
			timer = time.NewTimer(wait)
			timerC = timer.C
		}
	}

	log.Printf("[Bot.watchRespondChatQueue] START worker user_id=%s ch_cap=%d", userID, cap(inCh))

	for {
		if inCh == nil && activeFlush == nil && messageQueue.Len() == 0 {
			log.Printf("[Bot.watchRespondChatQueue] STOP: channel RespondChat ditutup dan antrean kosong user_id=%s", userID)
			return
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			log.Printf("[Bot.watchRespondChatQueue] STOP: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
			return

		case qm, ok := <-inCh:
			if !ok {
				log.Printf("[Bot.watchRespondChatQueue] Channel RespondChat ditutup, menghabiskan sisa antrean user_id=%s pending=%d", userID, messageQueue.Len())
				inCh = nil
				continue
			}
			if qm == nil {
				log.Printf("[Bot.watchRespondChatQueue] SKIP: ok=%v qm_nil=%v user_id=%s", ok, qm == nil, userID)
				continue
			}

			currentQM := qm
			messageQueue.PushBack(func() (time.Duration, func() []*ms_models.Message) {
				currentQM.Mutex.Lock()
				wait := currentQM.MaxWait
				qmLenInit := len(currentQM.BuffMessage)
				currentQM.Mutex.Unlock()

				if wait <= 0 {
					wait = time.Second
				}

				log.Printf("[Bot.watchRespondChatQueue] Queue diterima user_id=%s init_len=%d wait=%s pending=%d", userID, qmLenInit, wait, messageQueue.Len())

				return wait, func() []*ms_models.Message {
					b.Mutex.Lock()
					currentQM.Mutex.Lock()
					var buff []*ms_models.Message = currentQM.BuffMessage

					currentQM.BuffMessage = nil
					clearedRef := false
					if b.RCReferenceRN == currentQM {
						b.RCReferenceRN = nil
						clearedRef = true
					}

					currentQM.Mutex.Unlock()
					b.Mutex.Unlock()

					log.Printf("[Bot.watchRespondChatQueue] Buffer diambil user_id=%s buff_len=%d cleared_ref=%v", userID, len(buff), clearedRef)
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
					log.Printf("[Bot.watchRespondChatQueue] SKIP: RespondChat kosong/nil user_id=%s", uid)
					return
				}

				reqAnswer := TranslateMultipleMessageToRequestAnswer(batch)
				log.Printf("[Bot.watchRespondChatQueue] Memanggil AskAIMessageAnswer user_id=%s model=%s req_len=%d", uid, *userModelPref.RespondChat, len(reqAnswer))
				aiStart := time.Now()
				resp := AskAIMessageAnswer(workerCtx, *userAiCred.GeminiAPIKeyEnc, prompt, *userModelPref.RespondChat, reqAnswer)
				if len(resp) == 0 {
					log.Printf("[Bot.watchRespondChatQueue] REQUEUE: respons AI kosong/nil, memasukkan ulang ke AppendRespondChat user_id=%s batch_len=%d ai_dur=%s dur=%s", uid, len(batch), time.Since(aiStart), time.Since(startedAt))
					requeued := 0
					for _, pm := range batch {
						if pm == nil {
							continue
						}
						bot.AppendRespondChat(workerCtx, pm)
						requeued++
					}
					log.Printf("[Bot.watchRespondChatQueue] REQUEUE selesai user_id=%s requeued=%d/%d", uid, requeued, len(batch))
					return
				}
				log.Printf("[Bot.watchRespondChatQueue] AskAIMessageAnswer selesai user_id=%s resp_len=%d ai_dur=%s", uid, len(resp), time.Since(aiStart))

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
