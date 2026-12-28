package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genai"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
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

		var jid string = *msg.ChatJID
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

func AskAIMessageAnswer(ctx context.Context, key, prompt, model string, reqs []*RequestAnswer) []*ResponseAnswer {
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

func MergeMultipleResponseToMessageAndCreateTransaction(ctx context.Context, responses []*ResponseClassification, messages []*ms_models.Message) error {
	if len(responses) == 0 {
		return errors.New("responses is empty")
	}
	if len(messages) == 0 {
		return errors.New("messages is empty")
	}

	respByWAID := make(map[string]*ResponseClassification, len(responses))
	for _, resp := range responses {
		if resp == nil || resp.ID == "" {
			continue
		}
		respByWAID[resp.ID] = resp
	}

	for i, msg := range messages {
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

			var txDatePtr *time.Time
			if msg.CreatedAt != nil && strings.TrimSpace(*msg.CreatedAt) != "" {
				raw := strings.TrimSpace(*msg.CreatedAt)
				var parsed time.Time
				var parseErr error

				// Coba RFC3339 / RFC3339Nano dulu, lalu format umum kalau perlu
				parsed, parseErr = time.Parse(time.RFC3339Nano, raw)
				if parseErr != nil {
					parsed, parseErr = time.Parse(time.RFC3339, raw)
				}
				if parseErr != nil {
					parsed, parseErr = time.Parse("2006-01-02 15:04:05", raw)
				}

				if parseErr == nil {
					txDate := parsed
					txDatePtr = &txDate
				}
			}

			if txDatePtr == nil {
				now := time.Now().UTC()
				txDatePtr = &now
			}

			trx := &pg_models.Transaction{
				UserID:          parsedUserID,
				Type:            txType,
				Amount:          *resp.Amount,
				TransactionDate: txDatePtr,
				Description:     txDesc,
				SourceMessageID: &waID,
			}

			if trx.Post(ctx) != http.StatusOK {
				continue
			}

			TsD, stat := trx.Get(ctx)
			if stat != http.StatusOK || len(TsD) == 0 {
				continue
			}

			idtsm := TsD[0].ID.String()

			messages[i].TransactionID = &idtsm
		}
	}

	return nil
}

func AskAIMessageClassification(key, prompt, model string, reqs []*RequestClassification) []*ResponseClassification {
	// Dalam Asumsi Tanpa Media
	start := time.Now()
	log.Printf("[AskAIMessageClassification] START model=%s req_len=%d prompt_len=%d key_empty=%v", model, len(reqs), len(prompt), strings.TrimSpace(key) == "")

	data := make([]RequestClassification, 0, len(reqs))
	for _, r := range reqs {
		if r != nil {
			data = append(data, RequestClassification{ID: r.ID, Text: r.Text})
		}
	}
	if len(data) == 0 {
		log.Printf("[AskAIMessageClassification] [1/5] SKIP: data kosong setelah filter nil model=%s dur=%s", model, time.Since(start))
		return nil
	}

	payload, err := json.Marshal(data)
	if err != nil {
		log.Printf("[AskAIMessageClassification] [1/5] FAIL: json.Marshal error model=%s dur=%s err=%v", model, time.Since(start), err)
		return nil
	}
	log.Printf("[AskAIMessageClassification] [1/5] OK: payload siap model=%s data_len=%d payload_bytes=%d", model, len(data), len(payload))

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: key, Backend: genai.BackendGeminiAPI})
	if err != nil {
		log.Printf("[AskAIMessageClassification] [2/5] FAIL: genai.NewClient error model=%s dur=%s err=%v", model, time.Since(start), err)
		return nil
	}
	log.Printf("[AskAIMessageClassification] [2/5] OK: genai client dibuat model=%s", model)

	combined := prompt + "\n\n" + string(payload)

	log.Printf("[AskAIMessageClassification] [3/5] Memanggil GenerateContent model=%s", model)
	apiStart := time.Now()
	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(combined), nil)
	if err != nil {
		log.Printf("[AskAIMessageClassification] [3/5] FAIL: GenerateContent error model=%s api_dur=%s total_dur=%s err=%v", model, time.Since(apiStart), time.Since(start), err)
		return nil
	}
	if resp == nil {
		log.Printf("[AskAIMessageClassification] [3/5] FAIL: resp nil model=%s api_dur=%s total_dur=%s", model, time.Since(apiStart), time.Since(start))
		return nil
	}
	log.Printf("[AskAIMessageClassification] [3/5] OK: GenerateContent selesai model=%s api_dur=%s", model, time.Since(apiStart))

	rawText := resp.Text()
	log.Printf("[AskAIMessageClassification] [4/5] Parsing JSON response model=%s raw_len=%d", model, len(rawText))

	var out []*ResponseClassification
	if err := json.Unmarshal([]byte(rawText), &out); err != nil {
		log.Printf("[AskAIMessageClassification] [4/5] FAIL: json.Unmarshal error model=%s dur=%s err=%v raw=%q", model, time.Since(start), err, rawText)
		return nil
	}

	fmt.Println("Ini Out Nya: ", out)

	log.Printf("[AskAIMessageClassification] [5/5] END OK: model=%s out_len=%d total_dur=%s", model, len(out), time.Since(start))
	return out
}

type RequestContactClassification struct {
	JID      string `json:"jid"`
	ChatKind string `json:"chat_kind"` // DIANTARA
	Name     string `json:"name"`
}

type ResponseContactClassification struct {
	JID           string `json:"jid"`
	RelationLabel string `json:"relation_label"`
}

func TranslateMultipleChatEntitiesToRequestContact(d []*pg_models.ChatEntities) []*RequestContactClassification {
	out := make([]*RequestContactClassification, 0, len(d))
	for _, entity := range d {
		if entity == nil {
			continue
		}

		req := &RequestContactClassification{}
		if entity.WaJid != nil {
			req.JID = *entity.WaJid
		}
		if entity.Kind != nil {
			req.ChatKind = *entity.Kind
		}
		if entity.DisplayName != nil {
			req.Name = *entity.DisplayName
		}

		// Skip kalau JID kosong agar tidak membingungkan mapping balik ke entity
		if strings.TrimSpace(req.JID) == "" {
			continue
		}

		out = append(out, req)
	}

	return out
}

func MergeMultipleResponseContactToChatEntities(d []*pg_models.ChatEntities, resp []*ResponseContactClassification) int {
	if len(d) == 0 || len(resp) == 0 {
		return 0
	}

	labelByJID := make(map[string]string, len(resp))
	for _, r := range resp {
		if r == nil || strings.TrimSpace(r.JID) == "" || strings.TrimSpace(r.RelationLabel) == "" {
			continue
		}
		labelByJID[strings.TrimSpace(r.JID)] = strings.TrimSpace(r.RelationLabel)
	}

	updatedCount := 0
	now := time.Now().UTC()
	classifiedBy := models_enums.AIAgent

	for _, entity := range d {
		if entity == nil || entity.WaJid == nil || strings.TrimSpace(*entity.WaJid) == "" {
			continue
		}

		label, ok := labelByJID[strings.TrimSpace(*entity.WaJid)]
		if !ok {
			continue
		}

		rel := label
		ts := now
		by := classifiedBy

		entity.Relation = &rel
		entity.ClassifiedAt = &ts
		entity.ClassifiedBy = &by
		updatedCount++
	}

	return updatedCount
}
func AskAIContactClassification(key, prompt, model string, reqs []*RequestContactClassification) []*ResponseContactClassification {
	start := time.Now()
	log.Printf("[AskAIContactClassification] START model=%s reqs_len=%d prompt_len=%d key_len=%d", model, len(reqs), len(prompt), len(strings.TrimSpace(key)))

	// [1/6] Validasi input awal
	if len(reqs) == 0 || strings.TrimSpace(key) == "" || strings.TrimSpace(model) == "" {
		log.Printf("[AskAIContactClassification] [1/6] SKIP: input tidak valid (reqs_empty=%v key_empty=%v model_empty=%v)", len(reqs) == 0, strings.TrimSpace(key) == "", strings.TrimSpace(model) == "")
		return nil
	}
	log.Printf("[AskAIContactClassification] [1/6] OK: input awal valid model=%s", model)

	// [2/6] Filter request yang punya JID
	data := make([]RequestContactClassification, 0, len(reqs))
	skipNil := 0
	skipEmptyJID := 0
	for _, r := range reqs {
		if r == nil {
			skipNil++
			continue
		}
		if strings.TrimSpace(r.JID) == "" {
			skipEmptyJID++
			continue
		}
		data = append(data, *r)
	}
	if len(data) == 0 {
		log.Printf("[AskAIContactClassification] [2/6] SKIP: tidak ada data valid (skip_nil=%d skip_empty_jid=%d)", skipNil, skipEmptyJID)
		return nil
	}
	log.Printf("[AskAIContactClassification] [2/6] OK: data terfilter valid=%d skip_nil=%d skip_empty_jid=%d", len(data), skipNil, skipEmptyJID)

	// [3/6] Marshal payload JSON
	payload, err := json.Marshal(data)
	if err != nil {
		log.Printf("[AskAIContactClassification] [3/6] FAIL: json.Marshal error err=%v dur=%s", err, time.Since(start))
		return nil
	}
	log.Printf("[AskAIContactClassification] [3/6] OK: payload siap bytes=%d", len(payload))

	// [4/6] Buat client genai
	ctx := context.Background()
	log.Printf("[AskAIContactClassification] [4/6] Membuat genai client model=%s key_prefix=%q", model, func() string {
		if len(key) > 6 {
			return key[:6] + "..."
		}
		return "<short>"
	}())
	client, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: key, Backend: genai.BackendGeminiAPI})
	if err != nil {
		log.Printf("[AskAIContactClassification] [4/6] FAIL: genai.NewClient error err=%v dur=%s", err, time.Since(start))
		return nil
	}
	log.Printf("[AskAIContactClassification] [4/6] OK: genai client dibuat")

	// [5/6] Panggil GenerateContent
	combined := prompt + "\n\n" + string(payload)
	log.Printf("[AskAIContactClassification] [5/6] Memanggil GenerateContent model=%s payload_bytes=%d", model, len(payload))
	apiStart := time.Now()
	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(combined), nil)
	if err != nil {
		log.Printf("[AskAIContactClassification] [5/6] FAIL: GenerateContent error model=%s api_dur=%s total_dur=%s err=%v", model, time.Since(apiStart), time.Since(start), err)
		return nil
	}
	if resp == nil {
		log.Printf("[AskAIContactClassification] [5/6] FAIL: resp nil model=%s api_dur=%s total_dur=%s", model, time.Since(apiStart), time.Since(start))
		return nil
	}

	rawText := resp.Text()
	log.Printf("[AskAIContactClassification] [5/6] OK: respons diterima model=%s api_dur=%s resp_len=%d", model, time.Since(apiStart), len(rawText))

	// [6/6] Unmarshal JSON response
	var out []*ResponseContactClassification
	if err := json.Unmarshal([]byte(rawText), &out); err != nil {
		log.Printf("[AskAIContactClassification] [6/6] FAIL: json.Unmarshal error err=%v raw_resp=%q total_dur=%s", err, rawText, time.Since(start))
		return nil
	}

	log.Printf("[AskAIContactClassification] END OK: parsed=%d model=%s total_dur=%s", len(out), model, time.Since(start))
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
