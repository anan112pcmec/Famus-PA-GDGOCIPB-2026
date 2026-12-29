package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genai"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func isGemma4Model(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	m = strings.TrimPrefix(m, "models/")
	return strings.HasPrefix(m, "gemma-4-")
}

func newThinkingConfigForModel(model string) *genai.ThinkingConfig {
	if isGemma3Model(model) {
		return nil
	}
	if isGemma4Model(model) {
		// Gemma 4 di Gemini API hanya mendukung MINIMAL dan HIGH ("MEDIUM" ditolak HTTP 400),
		// jadi agar minimal setara medium, pakai HIGH.
		return &genai.ThinkingConfig{
			ThinkingLevel: genai.ThinkingLevelHigh,
		}
	}
	return &genai.ThinkingConfig{
		ThinkingLevel: genai.ThinkingLevelMedium,
	}
}

type RequestAnswer struct {
	JID         string `json:"jid"`
	Text        string `json:"text"`
	MediaBuffer []byte `json:"media,omitempty"`
}

type ResponseAnswer struct {
	JID       string `json:"jid"`
	DidAnswer bool   `json:"did_answer"`
	Text      string `json:"text"`
}

func TranslateMultipleMessageToRequestAnswer(m []*ms_models.Message) []*RequestAnswer {
	out := make([]*RequestAnswer, 0, len(m))
	index := make(map[string]int, len(m)) // jid -> posisi di out
	seen := make(map[string]struct{}, len(m))

	for _, msg := range m {
		if msg == nil || msg.Text == nil || msg.ChatJID == nil {
			continue
		}

		jid := strings.TrimSpace(*msg.ChatJID)
		if jid == "" {
			continue
		}

		text := *msg.Text
		if strings.TrimSpace(text) == "" {
			continue
		}

		if msg.WAMessageID != nil {
			if waID := strings.TrimSpace(*msg.WAMessageID); waID != "" {
				key := jid + "\x00" + waID
				if _, dup := seen[key]; dup {
					continue
				}
				seen[key] = struct{}{}
			}
		}

		if i, ok := index[jid]; ok {
			out[i].Text += "\n" + text
			continue
		}
		index[jid] = len(out)
		out = append(out, &RequestAnswer{JID: jid, Text: text})
	}

	return out
}

func newAnswerResponseSchema() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeArray,
		Items: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"jid":        {Type: genai.TypeString},
				"did_answer": {Type: genai.TypeBoolean},
				"text":       {Type: genai.TypeString},
			},
			Required: []string{"jid", "did_answer", "text"},
		},
	}
}

func logRawAnswerResponse(model, stage string, resp *genai.GenerateContentResponse) {
	if resp == nil {
		log.Printf("[AskAIMessageAnswer] [%s] RAW_RESP model=%s body=<nil>", stage, model)
		return
	}

	rawRespJSON, err := json.Marshal(resp)
	if err != nil {
		log.Printf("[AskAIMessageAnswer] [%s] RAW_RESP model=%s marshal_err=%v fallback=%+v", stage, model, err, resp)
		return
	}
	log.Printf("[AskAIMessageAnswer] [%s] RAW_RESP model=%s bytes=%d body=%s", stage, model, len(rawRespJSON), string(rawRespJSON))
}

func logRawAnswerError(model string, err error) {
	if err == nil {
		return
	}

	var apiErr genai.APIError
	var apiErrPtr *genai.APIError
	switch {
	case errors.As(err, &apiErrPtr) && apiErrPtr != nil:
		if rawErr, mErr := json.Marshal(apiErrPtr); mErr == nil {
			log.Printf("[AskAIMessageAnswer] [3/5] RAW_ERR_API model=%s type=%T body=%s", model, err, string(rawErr))
			return
		}
	case errors.As(err, &apiErr):
		if rawErr, mErr := json.Marshal(apiErr); mErr == nil {
			log.Printf("[AskAIMessageAnswer] [3/5] RAW_ERR_API model=%s type=%T body=%s", model, err, string(rawErr))
			return
		}
	}

	log.Printf("[AskAIMessageAnswer] [3/5] RAW_ERR model=%s type=%T err=%v", model, err, err)
}

func AskAIMessageAnswer(ctx context.Context, key, prompt, model string, reqs []*RequestAnswer) []*ResponseAnswer {
	// Dalam Asumsi Tanpa Media
	start := time.Now()
	key = strings.TrimSpace(key)
	prompt = strings.TrimSpace(prompt)
	model = strings.TrimSpace(model)
	log.Printf("[AskAIMessageAnswer] START model=%s req_len=%d prompt_len=%d key_empty=%v", model, len(reqs), len(prompt), key == "")

	if key == "" || model == "" {
		log.Printf("[AskAIMessageAnswer] [1/5] SKIP: key atau model kosong (key_empty=%v model_empty=%v) dur=%s", key == "", model == "", time.Since(start))
		return nil
	}

	data := make([]RequestAnswer, 0, len(reqs))
	for _, r := range reqs {
		if r == nil {
			continue
		}
		jid := strings.TrimSpace(r.JID)
		if jid == "" {
			continue
		}
		data = append(data, RequestAnswer{JID: jid, Text: r.Text})
	}
	if len(data) == 0 {
		log.Printf("[AskAIMessageAnswer] [1/5] SKIP: data kosong setelah filter nil/jid kosong model=%s dur=%s", model, time.Since(start))
		return nil
	}

	payload, err := json.Marshal(data)
	if err != nil {
		log.Printf("[AskAIMessageAnswer] [1/5] FAIL: json.Marshal error model=%s dur=%s err=%v", model, time.Since(start), err)
		return nil
	}
	log.Printf("[AskAIMessageAnswer] [1/5] OK: payload siap model=%s data_len=%d payload_bytes=%d", model, len(data), len(payload))

	if ctx == nil {
		ctx = context.Background()
	}
	// Ikut batalkan request saat ctx pemanggil di-cancel, tetap dibatasi 2 menit agar tidak menggantung

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Printf("[AskAIMessageAnswer] [2/5] FAIL: genai.NewClient error model=%s dur=%s err=%v", model, time.Since(start), err)
		return nil
	}
	log.Printf("[AskAIMessageAnswer] [2/5] OK: genai client dibuat model=%s", model)

	// Gemma 3 di Gemini API menolak SystemInstruction (Developer instruction), JSON mode, dan ThinkingConfig
	var config *genai.GenerateContentConfig
	contents := string(payload)
	thinkingLevel := "NONE"
	if isGemma3Model(model) {
		if prompt != "" {
			contents = prompt + "\n\n\n\n\n" + string(payload)
		}
	} else {
		thinkingCfg := newThinkingConfigForModel(model)
		if thinkingCfg != nil {
			thinkingLevel = string(thinkingCfg.ThinkingLevel)
		}
		config = &genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   newAnswerResponseSchema(),
			ThinkingConfig:   thinkingCfg,
		}
		if prompt != "" {
			config.SystemInstruction = genai.NewContentFromText(prompt, genai.RoleUser)
		}
	}

	fmt.Println("Nih Promptnya:  ", prompt)
	fmt.Println("Nih Contentsnya:  ", contents)

	log.Printf("[AskAIMessageAnswer] [3/5] Memanggil GenerateContent model=%s structured=%v sys_instr=%v thinking=%s", model, config != nil, config != nil && config.SystemInstruction != nil, thinkingLevel)
	apiStart := time.Now()
	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(contents), config)
	apiDur := time.Since(apiStart)

	// Selalu cetak raw response begitu GenerateContent kembali, baik gagal maupun berhasil
	logRawAnswerResponse(model, "3/5", resp)
	if err != nil {
		log.Printf("[AskAIMessageAnswer] [3/5] FAIL: GenerateContent error model=%s api_dur=%s total_dur=%s err=%v", model, apiDur, time.Since(start), err)
		logRawAnswerError(model, err)
		return nil
	}
	if resp == nil {
		log.Printf("[AskAIMessageAnswer] [3/5] FAIL: resp nil model=%s api_dur=%s total_dur=%s", model, apiDur, time.Since(start))
		return nil
	}
	log.Printf("[AskAIMessageAnswer] [3/5] OK: GenerateContent selesai model=%s api_dur=%s", model, apiDur)

	rawText := resp.Text()
	cleanedText := stripJSONFence(rawText)
	log.Printf("[AskAIMessageAnswer] [4/5] RAW_TEXT model=%s raw_len=%d cleaned_len=%d raw=%q cleaned=%q", model, len(rawText), len(cleanedText), rawText, cleanedText)

	if cleanedText == "" {
		log.Printf("[AskAIMessageAnswer] [4/5] FAIL: respons teks kosong model=%s dur=%s", model, time.Since(start))
		return nil
	}

	var rawOut []*ResponseAnswer
	if err := json.Unmarshal([]byte(cleanedText), &rawOut); err != nil {
		log.Printf("[AskAIMessageAnswer] [4/5] FAIL: json.Unmarshal error model=%s dur=%s err=%v raw=%q cleaned=%q", model, time.Since(start), err, rawText, cleanedText)
		return nil
	}

	// Buang elemen nil atau jid kosong agar balasan seperti [null] tetap memicu requeue di pemanggil
	out := make([]*ResponseAnswer, 0, len(rawOut))
	for _, item := range rawOut {
		if item == nil {
			continue
		}
		item.JID = strings.TrimSpace(item.JID)
		if item.JID == "" {
			continue
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		log.Printf("[AskAIMessageAnswer] [4/5] FAIL: tidak ada item valid setelah filter (raw_out_len=%d) model=%s dur=%s", len(rawOut), model, time.Since(start))
		return nil
	}

	if outJSON, mErr := json.Marshal(out); mErr == nil {
		log.Printf("[AskAIMessageAnswer] [5/5] END OK: model=%s out_len=%d total_dur=%s out=%s", model, len(out), time.Since(start), string(outJSON))
	} else {
		log.Printf("[AskAIMessageAnswer] [5/5] END OK: model=%s out_len=%d total_dur=%s out_marshal_err=%v", model, len(out), time.Since(start), mErr)
	}
	return out
}

type RequestClassification struct {
	ID   string `json:"id"`
	Text string `json:"text,omitempty"`
	// Jangan kirim raw bytes ke JSON payload LLM agar token tidak meledak.
	// Simpan referensi buffer secara internal di Go jika dibutuhkan.
	MediaBuffer []byte `json:"media,omitempty"`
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
	seen := make(map[string]struct{}, len(m))

	for _, msg := range m {
		if msg == nil || msg.WAMessageID == nil {
			continue
		}

		waID := strings.TrimSpace(*msg.WAMessageID)
		if waID == "" {
			continue
		}
		if _, dup := seen[waID]; dup {
			continue
		}

		text := ""
		if msg.Text != nil {
			text = *msg.Text
		}

		var mediaBuf []byte
		if msg.Media != nil && len(*msg.Media) > 0 {
			first := (*msg.Media)[0]
			if len(first.BufferMedia) > 0 {
				mediaBuf = append([]byte(nil), first.BufferMedia...)
			}
		}

		// Skip jika tidak ada teks maupun media
		if strings.TrimSpace(text) == "" && len(mediaBuf) == 0 {
			continue
		}

		seen[waID] = struct{}{}
		out = append(out, &RequestClassification{
			ID:          waID,
			Text:        text,
			MediaBuffer: mediaBuf,
		})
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
	if ctx == nil {
		ctx = context.Background()
	}

	respByWAID := make(map[string]*ResponseClassification, len(responses))
	for _, resp := range responses {
		if resp == nil {
			continue
		}
		id := strings.TrimSpace(resp.ID)
		if id == "" {
			continue
		}
		if _, exists := respByWAID[id]; exists {
			log.Printf("[MergeClassification] DUPLICATE response untuk wa_id=%s, memakai data terakhir", id)
		}
		respByWAID[id] = resp
	}

	matched := 0
	for i, msg := range messages {
		if msg == nil || msg.WAMessageID == nil {
			continue
		}
		waID := strings.TrimSpace(*msg.WAMessageID)
		if waID == "" {
			continue
		}

		resp, ok := respByWAID[waID]
		if !ok || resp == nil {
			log.Printf("[MergeClassification] SKIP: tidak ada response AI untuk wa_id=%s", waID)
			continue
		}
		matched++

		chatType := strings.TrimSpace(resp.ChatType)
		if chatType != "" {
			msg.ChatType = &chatType
		}
		urgency := strings.TrimSpace(resp.Urgency)
		if urgency != "" {
			msg.Urgency = &urgency
		}

		txTypeRaw := ""
		if resp.TransactionType != nil {
			txTypeRaw = strings.ToUpper(strings.TrimSpace(*resp.TransactionType))
		}
		isValidTxType := txTypeRaw == "INCOME" || txTypeRaw == "EXPENSE"
		hasValidAmount := resp.Amount != nil && *resp.Amount > 0 && !math.IsNaN(*resp.Amount) && !math.IsInf(*resp.Amount, 0)
		alreadyLinked := msg.TransactionID != nil && strings.TrimSpace(*msg.TransactionID) != ""

		isTransactional := strings.EqualFold(chatType, models_enums.ChatTransaksional)
		if isTransactional && isValidTxType && hasValidAmount && !alreadyLinked {
			if msg.UserID == nil {
				log.Printf("[MergeClassification] SKIP trx: UserID nil wa_id=%s", waID)
				continue
			}
			parsedUserID, err := uuid.Parse(strings.TrimSpace(*msg.UserID))
			if err != nil {
				log.Printf("[MergeClassification] SKIP trx: UserID tidak valid wa_id=%s user_id=%q err=%v", waID, *msg.UserID, err)
				continue
			}

			txType := txTypeRaw

			var txDesc *string
			if resp.TransactionDescription != nil {
				trimmedDesc := strings.TrimSpace(*resp.TransactionDescription)
				if trimmedDesc != "" {
					txDesc = &trimmedDesc
				}
			}

			var txDatePtr *time.Time
			if msg.CreatedAt != nil && strings.TrimSpace(*msg.CreatedAt) != "" {
				raw := strings.TrimSpace(*msg.CreatedAt)
				parsed, parseErr := time.Parse(time.RFC3339Nano, raw)
				if parseErr != nil {
					parsed, parseErr = time.Parse(time.RFC3339, raw)
				}
				if parseErr != nil {
					// Sesuaikan lokasi (mis. time.LoadLocation("Asia/Jakarta")) jika CreatedAt tanpa offset adalah waktu WIB
					parsed, parseErr = time.Parse("2006-01-02 15:04:05", raw)
				}
				if parseErr == nil {
					txDate := parsed
					txDatePtr = &txDate
				} else {
					log.Printf("[MergeClassification] WARN: gagal parse CreatedAt=%q wa_id=%s, pakai time.Now().UTC()", raw, waID)
				}
			}
			if txDatePtr == nil {
				now := time.Now().UTC()
				txDatePtr = &now
			}

			waIDCopy := waID
			trx := &pg_models.Transaction{
				UserID:          parsedUserID,
				Type:            &txType,
				Amount:          *resp.Amount,
				TransactionDate: txDatePtr,
				Description:     txDesc,
				SourceMessageID: &waIDCopy,
			}

			postStatus := trx.Post(ctx)
			if postStatus != http.StatusOK && postStatus != http.StatusCreated {
				log.Printf("[MergeClassification] FAIL trx.Post wa_id=%s status=%d", waID, postStatus)
				continue
			}

			TsD, stat := trx.Get(ctx)
			if stat != http.StatusOK || len(TsD) == 0 {
				log.Printf("[MergeClassification] FAIL trx.Get wa_id=%s status=%d len=%d", waID, stat, len(TsD))
				continue
			}

			idtsm := TsD[0].ID.String()
			messages[i].TransactionID = &idtsm
		}
	}

	if matched == 0 {
		return errors.New("no AI responses matched any message WAMessageID")
	}
	return nil
}

func newClassificationResponseSchema() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeArray,
		Items: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"id":                      {Type: genai.TypeString},
				"chat_type":               {Type: genai.TypeString},
				"urgency":                 {Type: genai.TypeString},
				"transaction_type":        {Type: genai.TypeString, Nullable: genai.Ptr(true)},
				"transaction_description": {Type: genai.TypeString, Nullable: genai.Ptr(true)},
				"amount":                  {Type: genai.TypeNumber, Nullable: genai.Ptr(true)},
			},
			Required: []string{"id", "chat_type", "urgency"},
		},
	}
}

func isGemma3Model(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	m = strings.TrimPrefix(m, "models/")
	return strings.HasPrefix(m, "gemma-3-")
}

func stripJSONFence(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	idx := strings.Index(s, "\n")
	if idx == -1 {
		return s
	}
	s = strings.TrimSpace(s[idx+1:])
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}

func logRawGenAIMessageClassificationResponse(model, stage string, resp *genai.GenerateContentResponse) {
	if resp == nil {
		log.Printf("[AskAIMessageClassification] [%s] RAW_RESP model=%s body=<nil>", stage, model)
		return
	}

	rawRespJSON, err := json.Marshal(resp)
	if err != nil {
		log.Printf("[AskAIMessageClassification] [%s] RAW_RESP model=%s marshal_err=%v fallback=%+v", stage, model, err, resp)
		return
	}
	log.Printf("[AskAIMessageClassification] [%s] RAW_RESP model=%s bytes=%d body=%s", stage, model, len(rawRespJSON), string(rawRespJSON))
}

func logRawGenAIMessageClassificationError(model string, err error) {
	if err == nil {
		return
	}

	var apiErr genai.APIError
	var apiErrPtr *genai.APIError
	switch {
	case errors.As(err, &apiErrPtr) && apiErrPtr != nil:
		if rawErr, mErr := json.Marshal(apiErrPtr); mErr == nil {
			log.Printf("[AskAIMessageClassification] [3/5] RAW_ERR_API model=%s type=%T body=%s", model, err, string(rawErr))
			return
		}
	case errors.As(err, &apiErr):
		if rawErr, mErr := json.Marshal(apiErr); mErr == nil {
			log.Printf("[AskAIMessageClassification] [3/5] RAW_ERR_API model=%s type=%T body=%s", model, err, string(rawErr))
			return
		}
	}

	log.Printf("[AskAIMessageClassification] [3/5] RAW_ERR model=%s type=%T err=%v", model, err, err)
}

func AskAIMessageClassification(ctx context.Context, key, prompt, model string, reqs []*RequestClassification) []*ResponseClassification {
	// Dalam Asumsi Tanpa Media
	start := time.Now()
	key = strings.TrimSpace(key)
	model = strings.TrimSpace(model)
	log.Printf("[AskAIMessageClassification] START model=%s req_len=%d prompt_len=%d key_empty=%v", model, len(reqs), len(prompt), key == "")

	if key == "" || model == "" {
		log.Printf("[AskAIMessageClassification] [1/5] SKIP: key atau model kosong (key_empty=%v model_empty=%v) dur=%s", key == "", model == "", time.Since(start))
		return nil
	}

	data := make([]RequestClassification, 0, len(reqs))
	for _, r := range reqs {
		if r == nil {
			continue
		}
		id := strings.TrimSpace(r.ID)
		if id == "" {
			continue
		}
		data = append(data, RequestClassification{ID: id, Text: r.Text})
	}
	if len(data) == 0 {
		log.Printf("[AskAIMessageClassification] [1/5] SKIP: data kosong setelah filter nil/id kosong model=%s dur=%s", model, time.Since(start))
		return nil
	}

	payload, err := json.Marshal(data)
	if err != nil {
		log.Printf("[AskAIMessageClassification] [1/5] FAIL: json.Marshal error model=%s dur=%s err=%v", model, time.Since(start), err)
		return nil
	}
	log.Printf("[AskAIMessageClassification] [1/5] OK: payload siap model=%s data_len=%d payload_bytes=%d", model, len(data), len(payload))

	// Timeout 2 menit untuk mencegah goroutine menggantung, tetap cukup untuk latensi gemma-4-31b-it (log sebelumnya: 1m16.733042s)

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Printf("[AskAIMessageClassification] [2/5] FAIL: genai.NewClient error model=%s dur=%s err=%v", model, time.Since(start), err)
		return nil
	}
	log.Printf("[AskAIMessageClassification] [2/5] OK: genai client dibuat model=%s", model)

	combined := prompt + "\n\n\n\n\n" + string(payload)
	fmt.Println("Nih Promptnya:  ", combined)

	// Gemma 3 di Gemini API menolak JSON mode (HTTP 400 "JSON mode is not enabled for models/gemma-3-27b-it") dan ThinkingConfig
	var config *genai.GenerateContentConfig
	thinkingLevel := "NONE"
	if !isGemma3Model(model) {
		thinkingCfg := newThinkingConfigForModel(model)
		if thinkingCfg != nil {
			thinkingLevel = string(thinkingCfg.ThinkingLevel)
		}
		config = &genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   newClassificationResponseSchema(),
			ThinkingConfig:   thinkingCfg,
		}
	}

	log.Printf("[AskAIMessageClassification] [3/5] Memanggil GenerateContent model=%s structured=%v thinking=%s", model, config != nil, thinkingLevel)
	apiStart := time.Now()
	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(combined), config)
	apiDur := time.Since(apiStart)

	// Selalu cetak raw response begitu GenerateContent kembali, baik gagal maupun berhasil
	logRawGenAIMessageClassificationResponse(model, "3/5", resp)
	if err != nil {
		log.Printf("[AskAIMessageClassification] [3/5] FAIL: GenerateContent error model=%s api_dur=%s total_dur=%s err=%v", model, apiDur, time.Since(start), err)
		logRawGenAIMessageClassificationError(model, err)
		return nil
	}
	if resp == nil {
		log.Printf("[AskAIMessageClassification] [3/5] FAIL: resp nil model=%s api_dur=%s total_dur=%s", model, apiDur, time.Since(start))
		return nil
	}
	log.Printf("[AskAIMessageClassification] [3/5] OK: GenerateContent selesai model=%s api_dur=%s", model, apiDur)

	rawText := resp.Text()
	cleanedText := stripJSONFence(rawText)
	log.Printf("[AskAIMessageClassification] [4/5] RAW_TEXT model=%s raw_len=%d cleaned_len=%d raw=%q cleaned=%q", model, len(rawText), len(cleanedText), rawText, cleanedText)

	if cleanedText == "" {
		log.Printf("[AskAIMessageClassification] [4/5] FAIL: respons teks kosong model=%s dur=%s", model, time.Since(start))
		return nil
	}

	var out []*ResponseClassification
	if err := json.Unmarshal([]byte(cleanedText), &out); err != nil {
		log.Printf("[AskAIMessageClassification] [4/5] FAIL: json.Unmarshal error model=%s dur=%s err=%v raw=%q cleaned=%q", model, time.Since(start), err, rawText, cleanedText)
		return nil
	}

	if outJSON, mErr := json.Marshal(out); mErr == nil {
		log.Printf("[AskAIMessageClassification] [5/5] END OK: model=%s out_len=%d total_dur=%s out=%s", model, len(out), time.Since(start), string(outJSON))
	} else {
		log.Printf("[AskAIMessageClassification] [5/5] END OK: model=%s out_len=%d total_dur=%s out_marshal_err=%v", model, len(out), time.Since(start), mErr)
	}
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
	seen := make(map[string]struct{}, len(d))

	for _, entity := range d {
		if entity == nil || entity.WaJid == nil {
			continue
		}

		// Simpan hasil TrimSpace agar payload ke LLM konsisten dengan key lookup saat merge
		jid := strings.TrimSpace(*entity.WaJid)
		if jid == "" {
			continue
		}

		dedupKey := strings.ToLower(jid)
		if _, dup := seen[dedupKey]; dup {
			continue
		}
		seen[dedupKey] = struct{}{}

		req := &RequestContactClassification{
			JID: jid,
		}
		if entity.Kind != nil {
			req.ChatKind = strings.TrimSpace(*entity.Kind)
		}
		if entity.DisplayName != nil {
			req.Name = strings.TrimSpace(*entity.DisplayName)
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
		if r == nil {
			continue
		}

		jid := strings.TrimSpace(r.JID)
		label := strings.TrimSpace(r.RelationLabel)
		if jid == "" || label == "" {
			continue
		}

		lookupKey := strings.ToLower(jid)
		if _, exists := labelByJID[lookupKey]; exists {
			log.Printf("[MergeContactClassification] DUPLICATE response untuk jid=%s, memakai data terakhir", jid)
		}
		labelByJID[lookupKey] = label
	}

	if len(labelByJID) == 0 {
		log.Printf("[MergeContactClassification] SKIP: tidak ada response AI valid (resp_len=%d)", len(resp))
		return 0
	}

	updatedCount := 0
	skippedUnmatched := 0
	now := time.Now().UTC()
	classifiedBy := models_enums.AIAgent

	for _, entity := range d {
		if entity == nil || entity.WaJid == nil {
			continue
		}

		jid := strings.TrimSpace(*entity.WaJid)
		if jid == "" {
			continue
		}

		label, ok := labelByJID[strings.ToLower(jid)]
		if !ok {
			skippedUnmatched++
			log.Printf("[MergeContactClassification] SKIP: tidak ada label AI untuk jid=%s", jid)
			continue
		}

		// Jika caller belum memfilter kontak manual, tambahkan pengecekan khusus
		// sesuai konstanta enum manual/user kamu sebelum menimpa field di bawah.

		rel := label
		ts := now
		by := classifiedBy

		entity.Relation = &rel
		entity.ClassifiedAt = &ts
		entity.ClassifiedBy = &by
		updatedCount++
	}

	if skippedUnmatched > 0 {
		log.Printf("[MergeContactClassification] PARTIAL: updated=%d unmatched=%d resp_valid=%d", updatedCount, skippedUnmatched, len(labelByJID))
	}

	return updatedCount
}

func newContactClassificationResponseSchema() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeArray,
		Items: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"jid":            {Type: genai.TypeString},
				"relation_label": {Type: genai.TypeString},
			},
			Required: []string{"jid", "relation_label"},
		},
	}
}

func logRawContactResponse(model, stage string, resp *genai.GenerateContentResponse) {
	if resp == nil {
		log.Printf("[AskAIContactClassification] [%s] RAW_RESP model=%s body=<nil>", stage, model)
		return
	}

	rawRespJSON, err := json.Marshal(resp)
	if err != nil {
		log.Printf("[AskAIContactClassification] [%s] RAW_RESP model=%s marshal_err=%v fallback=%+v", stage, model, err, resp)
		return
	}
	log.Printf("[AskAIContactClassification] [%s] RAW_RESP model=%s bytes=%d body=%s", stage, model, len(rawRespJSON), string(rawRespJSON))
}

func logRawContactError(model string, err error) {
	if err == nil {
		return
	}

	var apiErr genai.APIError
	var apiErrPtr *genai.APIError
	switch {
	case errors.As(err, &apiErrPtr) && apiErrPtr != nil:
		if rawErr, mErr := json.Marshal(apiErrPtr); mErr == nil {
			log.Printf("[AskAIContactClassification] [5/6] RAW_ERR_API model=%s type=%T body=%s", model, err, string(rawErr))
			return
		}
	case errors.As(err, &apiErr):
		if rawErr, mErr := json.Marshal(apiErr); mErr == nil {
			log.Printf("[AskAIContactClassification] [5/6] RAW_ERR_API model=%s type=%T body=%s", model, err, string(rawErr))
			return
		}
	}

	log.Printf("[AskAIContactClassification] [5/6] RAW_ERR model=%s type=%T err=%v", model, err, err)
}

func AskAIContactClassification(ctx context.Context, key, prompt, model string, reqs []*RequestContactClassification) []*ResponseContactClassification {
	start := time.Now()
	key = strings.TrimSpace(key)
	prompt = strings.TrimSpace(prompt)
	model = strings.TrimSpace(model)
	log.Printf("[AskAIContactClassification] START model=%s reqs_len=%d prompt_len=%d key_len=%d", model, len(reqs), len(prompt), len(key))

	// [1/6] Validasi input awal
	if len(reqs) == 0 || key == "" || model == "" {
		log.Printf("[AskAIContactClassification] [1/6] SKIP: input tidak valid (reqs_empty=%v key_empty=%v model_empty=%v) dur=%s", len(reqs) == 0, key == "", model == "", time.Since(start))
		return nil
	}
	log.Printf("[AskAIContactClassification] [1/6] OK: input awal valid model=%s", model)

	// [2/6] Filter request yang punya JID dan salin nilai tanpa memutasi input pemanggil
	data := make([]RequestContactClassification, 0, len(reqs))
	skipNil := 0
	skipEmptyJID := 0
	for _, r := range reqs {
		if r == nil {
			skipNil++
			continue
		}
		jid := strings.TrimSpace(r.JID)
		if jid == "" {
			skipEmptyJID++
			continue
		}
		data = append(data, RequestContactClassification{
			JID:      jid,
			ChatKind: r.ChatKind,
			Name:     r.Name,
		})
	}
	if len(data) == 0 {
		log.Printf("[AskAIContactClassification] [2/6] SKIP: tidak ada data valid (skip_nil=%d skip_empty_jid=%d) dur=%s", skipNil, skipEmptyJID, time.Since(start))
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

	log.Printf("[AskAIContactClassification] [4/6] Membuat genai client model=%s key_len=%d", model, len(key))
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Printf("[AskAIContactClassification] [4/6] FAIL: genai.NewClient error err=%v dur=%s", err, time.Since(start))
		return nil
	}
	log.Printf("[AskAIContactClassification] [4/6] OK: genai client dibuat")

	// [5/6] Panggil GenerateContent
	contents := string(payload)
	if prompt != "" {
		contents = prompt + "\n\n" + string(payload)
	}
	fmt.Println("Nih Promptnya:  ", contents)

	// Gemma 3 di Gemini API menolak JSON mode (HTTP 400 "JSON mode is not enabled for models/gemma-3-27b-it") dan ThinkingConfig
	var config *genai.GenerateContentConfig
	thinkingLevel := "NONE"
	if !isGemma3Model(model) {
		thinkingCfg := newThinkingConfigForModel(model)
		if thinkingCfg != nil {
			thinkingLevel = string(thinkingCfg.ThinkingLevel)
		}
		config = &genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   newContactClassificationResponseSchema(),
			ThinkingConfig:   thinkingCfg,
		}
	}

	log.Printf("[AskAIContactClassification] [5/6] Memanggil GenerateContent model=%s payload_bytes=%d structured=%v thinking=%s", model, len(payload), config != nil, thinkingLevel)
	apiStart := time.Now()
	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(contents), config)
	apiDur := time.Since(apiStart)

	// Selalu cetak raw response begitu GenerateContent kembali, baik gagal maupun berhasil
	logRawContactResponse(model, "5/6", resp)
	if err != nil {
		log.Printf("[AskAIContactClassification] [5/6] FAIL: GenerateContent error model=%s api_dur=%s total_dur=%s err=%v", model, apiDur, time.Since(start), err)
		logRawContactError(model, err)
		return nil
	}
	if resp == nil {
		log.Printf("[AskAIMessageContactClassification] [5/6] FAIL: resp nil model=%s api_dur=%s total_dur=%s", model, apiDur, time.Since(start))
		return nil
	}
	log.Printf("[AskAIContactClassification] [5/6] OK: respons diterima model=%s api_dur=%s", model, apiDur)

	// [6/6] Bersihkan fence JSON, unmarshal, dan filter item valid
	rawText := resp.Text()
	cleanedText := stripJSONFence(rawText)
	log.Printf("[AskAIContactClassification] [6/6] RAW_TEXT model=%s raw_len=%d cleaned_len=%d raw=%q cleaned=%q", model, len(rawText), len(cleanedText), rawText, cleanedText)

	if cleanedText == "" {
		log.Printf("[AskAIContactClassification] [6/6] FAIL: respons teks kosong model=%s dur=%s", model, time.Since(start))
		return nil
	}

	var rawOut []*ResponseContactClassification
	if err := json.Unmarshal([]byte(cleanedText), &rawOut); err != nil {
		log.Printf("[AskAIContactClassification] [6/6] FAIL: json.Unmarshal error err=%v raw=%q cleaned=%q total_dur=%s", err, rawText, cleanedText, time.Since(start))
		return nil
	}

	out := make([]*ResponseContactClassification, 0, len(rawOut))
	for _, item := range rawOut {
		if item == nil {
			continue
		}
		item.JID = strings.TrimSpace(item.JID)
		item.RelationLabel = strings.TrimSpace(item.RelationLabel)
		if item.JID == "" || item.RelationLabel == "" {
			continue
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		log.Printf("[AskAIContactClassification] [6/6] FAIL: tidak ada item valid setelah filter (raw_out_len=%d) model=%s total_dur=%s", len(rawOut), model, time.Since(start))
		return nil
	}

	if outJSON, mErr := json.Marshal(out); mErr == nil {
		log.Printf("[AskAIContactClassification] END OK: parsed=%d model=%s total_dur=%s out=%s", len(out), model, time.Since(start), string(outJSON))
	} else {
		log.Printf("[AskAIContactClassification] END OK: parsed=%d model=%s total_dur=%s out_marshal_err=%v", len(out), model, time.Since(start), mErr)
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
