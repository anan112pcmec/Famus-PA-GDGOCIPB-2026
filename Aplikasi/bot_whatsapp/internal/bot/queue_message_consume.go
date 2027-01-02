package bot

import (
	"bytes"
	"container/list"
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"Murot-pa/bot-whatsapp/internal/bot/smart_classification"
	"Murot-pa/bot-whatsapp/internal/cache"
	users_cache "Murot-pa/bot-whatsapp/internal/cache/users"
	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	mIO_models "Murot-pa/bot-whatsapp/internal/storage/minio/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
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
				aiResps := AskAIMessageClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.TextAnalyze,
					req)

				MergeMultipleResponseToMessageAndCreateTransaction(workerCtx, aiResps, batch)

				ce := u.GetChatEntities()
				st := u.GetSettings()
				for _, pm := range batch {
					if pm == nil {
						continue
					}

					var transaksi *pg_models.Transaction
					if pm.ChatType == nil || pm.Urgency == nil || strings.TrimSpace(*pm.ChatType) == "" || strings.TrimSpace(*pm.Urgency) == "" {
						chatType, Urgency := smart_classification.MessageClassificationOutput(pm.Text)
						pm.ChatType = &chatType
						pm.Urgency = &Urgency

						if chatType == models_enums.ChatTransaksional && *st.TrackTransactions {
							transaksi = smart_classification.TransactionClassification(pm)
						}
					}

					jidnya := ce[*pm.ChatJID]
					if jidnya != nil {
						idce := jidnya.ID.String()
						pm.ChatEntitiesID = &idce
					}

					go func(c context.Context, innerUID string, m *ms_models.Message, t *pg_models.Transaction, userData *users_cache.UserData, set *pg_models.UserSettings) {
						postStart := time.Now()
						if t != nil {
							tcpy := *t
							trxStatus := t.Post(c)
							if trxStatus != http.StatusCreated {
								log.Printf("Gagal membuat transaksi: %s", tcpy.ID.String())
							} else {
								userData.SendToWebsocket(websocket_event.NewNotificationingRealtimeEvents(websocket_event.NewTransaction, &tcpy))
							}
						}

						mcpy := *m
						if mcpy.EditedAt != nil && strings.TrimSpace(*mcpy.EditedAt) != "" {
							status := m.Patch(c)
							if status != http.StatusOK {
								log.Printf("[Bot.watchTOMMMessageQueue] FAIL Patch pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							userData.SendToWebsocket(websocket_event.NewNotificationingRealtimeEvents(websocket_event.EditMessages, &mcpy))
						} else {
							status := m.Post(c)
							if status != http.StatusCreated {
								log.Printf("[Bot.watchTOMMMessageQueue] FAIL Post pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							userData.SendToWebsocket(websocket_event.NewNotificationingRealtimeEvents(websocket_event.NewMessages, &mcpy))
						}

						if mcpy.HasMedia != nil && *mcpy.HasMedia && mcpy.Media != nil && len(*mcpy.Media) > 0 {
							media := (*mcpy.Media)[0]
							if !IsCaptureAllowed(*media.Extension, set) {
								return
							}
							mD := mIO_models.Media{
								UserId:    mcpy.UserID,
								Category:  media.Category,
								MessageId: mcpy.WAMessageID,
								Extension: media.Extension,
							}

							if status := mD.Post(c); status != http.StatusCreated {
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
					}(workerCtx, uid, pm, transaksi, u, st)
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
				aiResps := AskAIMessageClassification(
					workerCtx,
					*userAiCred.GeminiAPIKeyEnc,
					prompt,
					*userModelPref.MediaAnalyze,
					req)

				MergeMultipleResponseToMessageAndCreateTransaction(workerCtx, aiResps, batch)

				ce := u.GetChatEntities()
				st := u.GetSettings()

				for _, pm := range batch {
					if pm == nil {
						continue
					}
					var transaksi *pg_models.Transaction
					if pm.ChatType == nil || pm.Urgency == nil || strings.TrimSpace(*pm.ChatType) == "" || strings.TrimSpace(*pm.Urgency) == "" {
						chatType, Urgency := smart_classification.MessageClassificationOutput(pm.Text)
						pm.ChatType = &chatType
						pm.Urgency = &Urgency

						if chatType == models_enums.ChatTransaksional && *st.TrackTransactions {
							transaksi = smart_classification.TransactionClassification(pm)
						}
					}

					jidnya := ce[*pm.ChatJID]
					if jidnya != nil {
						idce := jidnya.ID.String()
						pm.ChatEntitiesID = &idce
					}

					go func(c context.Context, innerUID string, m *ms_models.Message, t *pg_models.Transaction, userData *users_cache.UserData) {
						postStart := time.Now()
						if t != nil {
							tcpy := *t
							trxStatus := t.Post(c)
							if trxStatus != http.StatusCreated {
								log.Printf("Gagal membuat transaksi: %s", tcpy.ID.String())
							} else {
								userData.SendToWebsocket(websocket_event.NewNotificationingRealtimeEvents(websocket_event.NewTransaction, &tcpy))
							}
						}

						mcpy := *m
						if mcpy.EditedAt != nil && strings.TrimSpace(*mcpy.EditedAt) != "" {
							status := m.Patch(c)
							if status != http.StatusOK {
								log.Printf("[Bot.watchTWMMessageQueue] FAIL Patch pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							userData.SendToWebsocket(websocket_event.NewNotificationingRealtimeEvents(websocket_event.EditMessages, &mcpy))
						} else {
							status := m.Post(c)
							if status != http.StatusCreated {
								log.Printf("[Bot.watchTWMMessageQueue] FAIL Post pesan user_id=%s status=%d dur=%s", innerUID, status, time.Since(postStart))
								return
							}
							userData.SendToWebsocket(websocket_event.NewNotificationingRealtimeEvents(websocket_event.NewMessages, &mcpy))
						}

						if mcpy.HasMedia != nil && *mcpy.HasMedia && mcpy.Media != nil && len(*mcpy.Media) > 0 {
							media := (*mcpy.Media)[0]
							mD := mIO_models.Media{
								UserId:    mcpy.UserID,
								Category:  media.Category,
								MessageId: mcpy.WAMessageID,
								Extension: media.Extension,
							}

							if status := mD.Post(c); status != http.StatusCreated {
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
					}(workerCtx, uid, pm, transaksi, u)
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

				if b.IsCanReply() != nil {
					return
				}

				if userModelPref == nil || userModelPref.RespondChat == nil || strings.TrimSpace(*userModelPref.RespondChat) == "" {
					return
				}

				reqAnswer := TranslateMultipleMessageToRequestAnswer(batch)
				resp := AskAIMessageAnswer(workerCtx, *userAiCred.GeminiAPIKeyEnc, prompt, *userModelPref.RespondChat, reqAnswer)

				sent := 0
				for _, r := range resp {
					if !r.DidAnswer {
						continue
					}
					if r.Text == "" {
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