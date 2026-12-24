package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genai"

	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type RequestAnswer struct {
	JID         string `json:"jid"`
	Text        string `json:"text"`
	MediaBuffer []byte `json:"media"`
}

type ResponseAnswer struct {
	JID       string `json:"jid"`
	DidAnswer bool   `json:"did_answer"`
	Text      string `json:"text"`
}

func TranslateMultipleMessageToRequestAnswer(m []*ms_models.Message) []*RequestAnswer {
	out := make([]*RequestAnswer, 0, len(m))
	index := make(map[string]int, len(m)) // jid -> posisi di out

	for _, msg := range m {
		if msg == nil || msg.Text == nil {
			continue
		}

		var jid string // isi dari field JID di msg
		if jid == "" {
			continue
		}

		if i, ok := index[jid]; ok {
			out[i].Text += "\n" + *msg.Text
			continue
		}
		index[jid] = len(out)
		out = append(out, &RequestAnswer{JID: jid, Text: *msg.Text})
	}

	return out
}

type RequestClassification struct {
	ID   string `json:"id"`
	Text string `json:"text,omitempty"`
	// Jangan kirim raw bytes ke JSON payload LLM agar token tidak meledak.
	// Simpan referensi buffer secara internal di Go jika dibutuhkan.
	MediaBuffer []byte `json:"media"`
}

type ResponseClassification struct {
	ID                     string   `json:"id"`
	ChatType               string   `json:"chat_type"`               // INi diantara OBROLAN_*(CURHAT, BIASA, PEKERJAAN, PRODUCTIVE, TRANSAKSIONAL, ANCAMAN, SPAM {salah satu diantara ini})
	Urgency                string   `json:"urgency"`                 // Ini diantara URGENT, PENTING, BIASA_SAJA, TIDAK_PENTING
	TransactionType        *string  `json:"transaction_type"`        // Ini diantara EXPENSE, INCOME
	TransactionDescription *string  `json:"transaction_description"` // ini udh di prompt gak lebih dari 8 kata
	Amount                 *float64 `json:"amount"`
}

func TranslateMultipleMessageToRequestClassification(m []*ms_models.Message) []*RequestClassification {
	out := make([]*RequestClassification, 0, len(m))
	for _, msg := range m {
		if msg == nil {
			continue
		}

		req := &RequestClassification{}
		if msg.WAMessageID != nil {
			req.ID = *msg.WAMessageID
		}
		if msg.Text != nil {
			req.Text = *msg.Text
		}

		// Aman dari nil pointer & index out of range
		if msg.Media != nil && len(*msg.Media) > 0 {
			first := (*msg.Media)[0]
			if len(first.BufferMedia) > 0 {
				req.MediaBuffer = first.BufferMedia
			}
		}

		out = append(out, req)
	}

	return out
}

func MergeMultipleResponseToMessage(responses []*ResponseClassification, messages []*ms_models.Message) (error, []*pg_models.Transaction) {
	if len(responses) == 0 {
		return errors.New("responses is empty"), nil
	}
	if len(messages) == 0 {
		return errors.New("messages is empty"), nil
	}

	transactions := make([]*pg_models.Transaction, 0)

	respByWAID := make(map[string]*ResponseClassification, len(responses))
	for _, resp := range responses {
		if resp == nil || resp.ID == "" {
			continue
		}
		respByWAID[resp.ID] = resp
	}

	now := time.Now().UTC()

	for _, msg := range messages {
		if msg == nil || msg.WAMessageID == nil || *msg.WAMessageID == "" {
			continue
		}

		resp, ok := respByWAID[*msg.WAMessageID]
		if !ok || resp == nil {
			continue
		}

		if resp.ChatType != "" {
			chatType := resp.ChatType
			msg.ChatType = &chatType
		}
		if resp.Urgency != "" {
			urgency := resp.Urgency
			msg.Urgency = &urgency
		}

		hasTransaction := strings.EqualFold(resp.ChatType, "OBROLAN_TRANSAKSIONAL") ||
			resp.TransactionType != nil ||
			resp.TransactionDescription != nil ||
			resp.Amount != nil

		if hasTransaction && resp.Amount != nil {
			var parsedUserID uuid.UUID
			if msg.UserID != nil && *msg.UserID != "" {
				uid, err := uuid.Parse(*msg.UserID)
				if err != nil {
					continue
				}
				parsedUserID = uid
			} else {
				continue
			}

			var txType *string
			if resp.TransactionType != nil && *resp.TransactionType != "" {
				t := *resp.TransactionType
				txType = &t
			}

			var txDesc *string
			if resp.TransactionDescription != nil && *resp.TransactionDescription != "" {
				d := *resp.TransactionDescription
				txDesc = &d
			}

			waID := *msg.WAMessageID
			createdAt := now
			updatedAt := now

			trx := &pg_models.Transaction{
				ID:              uuid.New(),
				UserID:          parsedUserID,
				Type:            txType,
				Amount:          *resp.Amount,
				TransactionDate: &createdAt,
				Description:     txDesc,
				SourceMessageID: &waID,
				CreatedAt:       &createdAt,
				UpdatedAt:       &updatedAt,
			}

			transactions = append(transactions, trx)
		}
	}

	return nil, transactions
}

func AskAIMessageClassification(key, prompt, model string, reqs []*RequestClassification) []*ResponseClassification {
	// Dalam Asumsi Tanpa Media

	data := make([]RequestClassification, 0, len(reqs))
	for _, r := range reqs {
		if r != nil {
			data = append(data, RequestClassification{ID: r.ID, Text: r.Text})
		}
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return nil
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: key, Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil
	}
	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(string(payload)), &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(prompt, genai.RoleUser),
		ResponseMIMEType:  "application/json",
	})
	if err != nil {
		return nil
	}

	var out []*ResponseClassification
	if err := json.Unmarshal([]byte(resp.Text()), &out); err != nil {
		return nil
	}
	return out
}

func AskAIMessageAnswer(key, prompt, model string, reqs []*RequestAnswer) []*ResponseAnswer {
	// Dalam Asumsi Tanpa Media

	data := make([]RequestAnswer, 0, len(reqs))
	for _, r := range reqs {
		if r != nil {
			data = append(data, RequestAnswer{JID: r.JID, Text: r.Text})
		}
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return nil
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: key, Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil
	}
	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(string(payload)), &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(prompt, genai.RoleUser),
		ResponseMIMEType:  "application/json",
	})
	if err != nil {
		return nil
	}

	var out []*ResponseAnswer
	if err := json.Unmarshal([]byte(resp.Text()), &out); err != nil {
		return nil
	}
	return out
}

func CountToken(key, model, mime string, media []byte) (int, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return 0, fmt.Errorf("buat client: %w", err)
	}

	contents := []*genai.Content{
		genai.NewContentFromParts(
			[]*genai.Part{genai.NewPartFromBytes(media, mime)},
			genai.RoleUser,
		),
	}

	resp, err := client.Models.CountTokens(ctx, model, contents, nil)
	if err != nil {
		return 0, fmt.Errorf("hitung token: %w", err)
	}

	return int(resp.TotalTokens), nil
}
