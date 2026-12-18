package ms_models

import "github.com/meilisearch/meilisearch-go"

type IndexWrapper struct {
	MessageIndex meilisearch.IndexManager
}

// MessageDoc = 1 dokumen Meilisearch = 1 pesan WhatsApp (teks dan/atau media).
// Flag: S = searchable, F = filterable, So = sortable.
type Message struct {
	ID               *string         `json:"id"`                          // PK: {user_id}_{wa_message_id} (hanya a-z A-Z 0-9 _ -)
	UserID           *string         `json:"user_id"`                     // F, tenant (uuid users.id dalam bentuk *string)
	WAMessageID      *string         `json:"wa_message_id"`               // F, id pesan dari WhatsApp
	SessionID        *string         `json:"session_id"`                  // F, -> bot_sessions.id
	ChatJID          *string         `json:"chat_jid"`                    // F, -> chat_entities.wa_jid
	ChatEntitiesID   *string         `json:"chat_entities_id"`            // F, id chat_entities di Postgres
	ChatName         *string         `json:"chat_name"`                   // S, snapshot nama ruang obrolan
	Kind             *string         `json:"kind"`                        // F, CONTACT | GROUP | COMMUNITY
	Relation         *string         `json:"relation"`                    // F
	SenderJID        *string         `json:"sender_jid"`                  // F, di grup: anggota yang mengirim
	SenderName       *string         `json:"sender_name"`                 // S, snapshot nama pengirim
	Nomor            *string         `json:"nomor,omitempty"`             // S, nomor kontak (opsional)
	IsFromMe         *bool           `json:"is_from_me"`                  // F
	IsBotReply       *bool           `json:"is_bot_reply"`                // F
	Text             *string         `json:"text"`                        // S, teks/caption; null bila hanya media
	ChatType         *string         `json:"chat_type"`                   // F, OBROLAN_*
	Urgency          *string         `json:"urgency"`                     // F, URGENT | PENTING | BIASA_SAJA | TIDAK_PENTING
	ProductiveReason *string         `json:"productive_reason,omitempty"` // S, bila chat_type OBROLAN_PRODUCTIVE
	HasMedia         *bool           `json:"has_media"`                   // F, true bila Media tidak kosong
	Media            *[]MessageMedia `json:"media"`                       // lampiran
	TransactionID    *string         `json:"transaction_id,omitempty"`    // F, -> transactions.id
	Seen             *bool           `json:"seen"`                        // F
	IsEdited         *bool           `json:"is_edited"`                   // F
	EditedAt         *int64          `json:"edited_at,omitempty"`         // F, So, unix detik
	SentAt           int64           `json:"sent_at"`                     // F, So, unix detik
}

func (Message) IndexName() string {
	return "message"
}

// MessageMedia = isi array media[] di dalam dokumen pesan.
type MessageMedia struct {
	MediaID          *string `json:"media_id"`                    // F, UUIDv7 = nama objek MinIO
	ObjectKey        *string `json:"object_key"`                  // path lengkap di bucket
	Category         *string `json:"category"`                    // F, IMAGE | DOCUMENT | AUDIO | VIDEO
	Extension        *string `json:"extension"`                   // F, jpg jpeg png webp pdf ogg opus mp3 m4a mp4
	MimeType         *string `json:"mime_type"`                   // mis. image/jpeg
	SizeBytes        *int64  `json:"size_bytes"`                  // F, So
	OriginalFilename *string `json:"original_filename,omitempty"` // S
}
