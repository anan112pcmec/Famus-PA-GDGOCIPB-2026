// Package pg_models = bentuk data sama seperti core-api, tanpa tag/hook GORM
// (bot tidak menyentuh tabel langsung, semua lewat core-api).
package pg_models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Users struct {
	ID           uuid.UUID  `json:"id"`
	Email        *string    `json:"email"`
	PasswordHash *string    `json:"password_hash"`
	DisplayName  *string    `json:"display_name"`
	PhoneNumber  *string    `json:"phone_number"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type UserAICredential struct {
	UserID          uuid.UUID  `json:"user_id"`
	GeminiAPIKeyEnc *[]byte    `json:"gemini_api_key_enc"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

type BotSession struct {
	ID                 uuid.UUID  `json:"id"`
	UserID             uuid.UUID  `json:"user_id"`
	PhoneNumber        *string    `json:"phone_number"`
	Status             *string    `json:"status"`
	PairingRequestedAt *time.Time `json:"pairing_requested_at"`
	PairedAt           *time.Time `json:"paired_at"`
	EndedAt            *time.Time `json:"ended_at"`
	CreatedAt          *time.Time `json:"created_at"`
}

type UserConstraintPrompt struct {
	UserID            uuid.UUID  `json:"user_id"`
	ThreatLevelPrompt *string    `json:"threat_level_prompt"`
	ChatTypePrompt    *string    `json:"chat_type_prompt"`
	TransactionPrompt *string    `json:"transaction_prompt"`
	UpdatedAt         *time.Time `json:"updated_at"`
}

type UserSettings struct {
	UserID                 uuid.UUID       `json:"user_id"`
	CaptureImages          *bool           `json:"capture_images"`
	CaptureDocuments       *bool           `json:"capture_documents"`
	CaptureAudio           *bool           `json:"capture_audio"`
	CaptureVideo           *bool           `json:"capture_video"`
	TrackTransactions      *bool           `json:"track_transactions"`
	ReplyWhenOnline        *bool           `json:"reply_when_online"`
	AutoReplyEnabled       *bool           `json:"auto_reply_enabled"`
	IdlePersonaDescription *string         `json:"idle_persona_description"`
	IdlePersonaStyle       *string         `json:"idle_persona_style"`
	IdlePersonaBoundaries  *string         `json:"idle_persona_boundaries"`
	ThreatSensitivity      *string         `json:"threat_sensitivity"`
	DashboardPreferences   json.RawMessage `json:"dashboard_preferences"`
	CreatedAt              *time.Time      `json:"created_at"`
	UpdatedAt              *time.Time      `json:"updated_at"`
}

type PrivacyRelationExclusion struct {
	ID        *int64     `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Relation  *string    `json:"relation"`
	CreatedAt *time.Time `json:"created_at"`
}

type ChatEntities struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	WaJid        *string    `json:"wa_jid"`
	Kind         *string    `json:"kind"`
	DisplayName  *string    `json:"display_name"`
	Relation     *string    `json:"relation"`
	ClassifiedAt *time.Time `json:"classified_at"`
	ClassifiedBy *string    `json:"classified_by"`
	Nomor        *string    `json:"nomor"`
	Awasi        *bool      `json:"awasi"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
}

type ScheduledChat struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	TargetJID   *string    `json:"target_jid"`
	TargetKind  *string    `json:"target_kind"`
	MessageText *string    `json:"message_text"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	Hari        *[]string  `json:"hari"`
	LastTakedAt *time.Time `json:"last_taked_at"`
	Nomor       *int       `json:"nomor"`
	DisplayName *string    `json:"display_name"`
	Relation    *string    `json:"relation"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}
