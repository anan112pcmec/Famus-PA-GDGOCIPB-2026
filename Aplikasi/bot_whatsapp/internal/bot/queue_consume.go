package bot

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"Murot-pa/bot-whatsapp/internal/cache"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	mIO_models "Murot-pa/bot-whatsapp/internal/storage/minio/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) watchTOMMMessageQueue(ctx context.Context) {
	if b == nil || b.TextOnlyMessage == nil {
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case qm, ok := <-b.TextOnlyMessage:
			if !ok || qm == nil {
				continue
			}

			qm.Mutex.Lock()
			wait := qm.MaxWait
			qm.Mutex.Unlock()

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
			qm.Mutex.Lock()
			var buff []*ms_models.Message = qm.BuffMessage
			qm.BuffMessage = nil
			if b.TOMReferenceRN == qm {
				b.TOMReferenceRN = nil
			}
			qm.Mutex.Unlock()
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
			if userModelPref == nil || userModelPref.TextAnalyze == nil || strings.TrimSpace(*userModelPref.TextAnalyze) == "" {
				continue
			}

			req := TranslateMultipleMessageToRequestClassification(buff)
			aiResps := AskAIMessageClassification(
				*userAiCred.GeminiAPIKeyEnc,
				MergeClassificationPrompt(ClassificationPrompt{ThreatLevel: *userConstraintPrompt.ThreatLevelPrompt, ChatTypePreference: *userConstraintPrompt.ChatTypePrompt, Transaction: *userConstraintPrompt.TransactionPrompt}),
				*userModelPref.MediaAnalyze,
				req)
			err, tx := MergeMultipleResponseToMessage(aiResps, buff)
			if err != nil {
				continue
			}

			for _, pm := range buff {
				if pm == nil {
					continue
				}
				go func(c context.Context, m *ms_models.Message) {
					if m.Post(c) != http.StatusOK {
						fmt.Println("Gagal memasukan data pesan")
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

						if mD.Post(c) != http.StatusOK {
							fmt.Println("Gagal memasukan data mio")
							return
						}

						if mD.PresignedPutUrl != nil && *mD.PresignedPutUrl != "" && len(media.BufferMedia) > 0 {
							reqPut, err := http.NewRequestWithContext(c, http.MethodPut, *mD.PresignedPutUrl, bytes.NewReader(media.BufferMedia))
							if err != nil {
								fmt.Println("Gagal membuat request presigned put:", err)
								return
							}
							if media.MimeType != nil && *media.MimeType != "" {
								reqPut.Header.Set("Content-Type", *media.MimeType)
							}
							respPut, err := http.DefaultClient.Do(reqPut)
							if err != nil {
								fmt.Println("Gagal upload ke presigned url:", err)
								return
							}
							respPut.Body.Close()
							if respPut.StatusCode < http.StatusOK || respPut.StatusCode >= http.StatusMultipleChoices {
								fmt.Println("Status presigned put tidak ok:", respPut.StatusCode)
								return
							}
						}
					}
				}(ctx, pm)
			}

			for _, t := range tx {
				if t == nil {
					continue
				}
				go func(c context.Context, ts *pg_models.Transaction) {
					if ts.Post(c) != http.StatusOK {
						fmt.Println("gagal memasukan data transaksi")
						return
					}
				}(ctx, t)
			}
		}
	}
}

func (b *Bot) watchTWMMessageQueue(ctx context.Context) {
	if b == nil || b.TextWithMediaMessage == nil {
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case qm, ok := <-b.TextWithMediaMessage:
			if !ok || qm == nil {
				continue
			}

			qm.Mutex.Lock()
			wait := qm.MaxWait
			qm.Mutex.Unlock()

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
			qm.Mutex.Lock()
			var buff []*ms_models.Message = qm.BuffMessage
			qm.BuffMessage = nil
			if b.TWMReferenceRN == qm {
				b.TWMReferenceRN = nil
			}
			qm.Mutex.Unlock()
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
			if userModelPref == nil || userModelPref.MediaAnalyze == nil || strings.TrimSpace(*userModelPref.MediaAnalyze) == "" {
				continue
			}

			req := TranslateMultipleMessageToRequestClassification(buff)
			aiResps := AskAIMessageClassification(
				*userAiCred.GeminiAPIKeyEnc,
				MergeClassificationPrompt(ClassificationPrompt{ThreatLevel: *userConstraintPrompt.ThreatLevelPrompt, ChatTypePreference: *userConstraintPrompt.ChatTypePrompt, Transaction: *userConstraintPrompt.TransactionPrompt}),
				*userModelPref.MediaAnalyze,
				req)
			err, tx := MergeMultipleResponseToMessage(aiResps, buff)
			if err != nil {
				continue
			}

			for _, pm := range buff {
				if pm == nil {
					continue
				}
				go func(c context.Context, m *ms_models.Message) {
					if m.Post(c) != http.StatusOK {
						fmt.Println("Gagal memasukan data pesan")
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

						if mD.Post(c) != http.StatusOK {
							fmt.Println("Gagal memasukan data mio")
							return
						}

						if mD.PresignedPutUrl != nil && *mD.PresignedPutUrl != "" && len(media.BufferMedia) > 0 {
							reqPut, err := http.NewRequestWithContext(c, http.MethodPut, *mD.PresignedPutUrl, bytes.NewReader(media.BufferMedia))
							if err != nil {
								fmt.Println("Gagal membuat request presigned put:", err)
								return
							}
							if media.MimeType != nil && *media.MimeType != "" {
								reqPut.Header.Set("Content-Type", *media.MimeType)
							}
							respPut, err := http.DefaultClient.Do(reqPut)
							if err != nil {
								fmt.Println("Gagal upload ke presigned url:", err)
								return
							}
							respPut.Body.Close()
							if respPut.StatusCode < http.StatusOK || respPut.StatusCode >= http.StatusMultipleChoices {
								fmt.Println("Status presigned put tidak ok:", respPut.StatusCode)
								return
							}
						}
					}
				}(ctx, pm)
			}

			for _, t := range tx {
				if t == nil {
					continue
				}
				go func(c context.Context, ts *pg_models.Transaction) {
					if ts.Post(c) != http.StatusOK {
						fmt.Println("gagal memasukan data transaksi")
						return
					}
				}(ctx, t)
			}
		}
	}
}

func (b *Bot) watchRespondChatQueue(ctx context.Context) {
	if b == nil || b.RespondChat == nil {
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case qm, ok := <-b.RespondChat:
			if !ok || qm == nil {
				continue
			}

			qm.Mutex.Lock()
			wait := qm.MaxWait
			qm.Mutex.Unlock()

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
			qm.Mutex.Lock()
			var buff []*ms_models.Message = qm.BuffMessage

			qm.BuffMessage = nil
			if b.RCReferenceRN == qm {
				b.RCReferenceRN = nil
			}

			qm.Mutex.Unlock()
			b.Mutex.Unlock()

			u, stat := cache.GlobalUsersDataCache.GetData(b.UserId.String())
			if stat != http.StatusOK || u == nil {
				continue
			}

			userModelPref := u.GetModelPreference()
			userAiCred := u.GetAICredential()
			userSettings := u.GetSettings()

			if *userSettings.ReplyWhenOnline && b.IsUserOnline {
				continue
			}
			if userModelPref == nil || userModelPref.RespondChat == nil || strings.TrimSpace(*userModelPref.RespondChat) == "" {
				continue
			}

			reqAnswer := TranslateMultipleMessageToRequestAnswer(buff)
			resp := AskAIMessageAnswer(*userAiCred.GeminiAPIKeyEnc, MergePersonaPrompt(PersonaPrompt{
				Style:       *userSettings.IdlePersonaStyle,
				Boundaries:  *userSettings.IdlePersonaBoundaries,
				Description: *userSettings.IdlePersonaDescription,
			}), *userModelPref.RespondChat, reqAnswer)

			if resp == nil {
				continue
			}

			for _, r := range resp {
				if !r.DidAnswer {
					continue
				}
				b.SendMessageTo(r.JID, r.Text)
			}

		}
	}
}
