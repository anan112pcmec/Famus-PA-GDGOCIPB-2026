package bot

import (
	"mime"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"

	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
)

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

type RequestAnswer struct {
	JID         string `json:"id"`
	Text        string `json:"text"`
	MediaBuffer []byte `json:"media"`
}

type ResponseAnswer struct {
	JID       string `json:"id"`
	DidAnswer bool   `json:"did_answer"`
	Text      string `json:"text"`
}

func TranslateMessageToRequest(m *ms_models.Message) RequestClassification {
	if m == nil {
		return RequestClassification{}
	}

	var req RequestClassification
	if m.ID != nil {
		req.ID = *m.ID
	}
	if m.Text != nil {
		req.Text = *m.Text
	}

	// Aman dari nil pointer & index out of range
	if m.Media != nil && len(*m.Media) > 0 {
		first := (*m.Media)[0]
		if len(first.BufferMedia) > 0 {
			req.MediaBuffer = first.BufferMedia
		}
	}

	return req
}

type QueueMessage struct {
	Mutex        sync.Mutex
	BuffMessage  []*ms_models.Message
	CreatedAt    time.Time
	MaxWait      time.Duration
	MaxBatchSize int64
}

func hasQuotedContext(waMsg *waE2E.Message) bool {
	if waMsg == nil {
		return false
	}
	if ext := waMsg.GetExtendedTextMessage(); ext != nil && ext.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if img := waMsg.GetImageMessage(); img != nil && img.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if vid := waMsg.GetVideoMessage(); vid != nil && vid.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if aud := waMsg.GetAudioMessage(); aud != nil && aud.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if doc := waMsg.GetDocumentMessage(); doc != nil && doc.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	return false
}

func pickExt(mimeType, filename string) string {
	if filename != "" {
		if ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), "."); ext != "" {
			return ext
		}
	}
	if mimeType != "" {
		clean := strings.Split(mimeType, ";")[0]
		if exts, err := mime.ExtensionsByType(clean); err == nil && len(exts) > 0 {
			ext := strings.TrimPrefix(strings.ToLower(exts[0]), ".")
			if ext == "jpe" {
				return "jpg"
			}
			return ext
		}
	}
	return ""
}

func buildSimpleMedia(category, mimeType string, sizeBytes int64, filename string, buffer []byte) ms_models.MessageMedia {
	if sizeBytes <= 0 && len(buffer) > 0 {
		sizeBytes = int64(len(buffer))
	}

	m := ms_models.MessageMedia{
		Category:    proto.String(category),
		BufferMedia: buffer,
	}
	if mimeType != "" {
		m.MimeType = proto.String(mimeType)
	}
	if sizeBytes > 0 {
		m.SizeBytes = proto.Int64(sizeBytes)
	}
	if filename != "" {
		m.OriginalFilename = proto.String(filename)
	}
	if ext := pickExt(mimeType, filename); ext != "" {
		m.Extension = proto.String(ext)
	}
	return m
}
