// Package pg_models = bentuk data sama seperti core-api, tanpa tag/hook GORM
// (bot tidak menyentuh tabel langsung, semua lewat core-api).
package pg_models

import (
	"encoding/json"
	"errors"
	"strings"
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
} // Passed
func (Users) CoreApiEndpointName() string {
	return "/users"
}

type AuthSession struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	IPAddress *string    `json:"ip_address"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt *time.Time `json:"created_at"`
} // Passed
func (AuthSession) CoreApiEndpointName() string {
	return "/auth-sessions"
}

type UserAICredential[T string | []byte] struct {
	UserID          uuid.UUID  `json:"user_id"`
	GeminiAPIKeyEnc *T         `json:"gemini_api_key_enc"`
	Tier            *string    `json:"tier"`
	UpdatedAt       *time.Time `json:"updated_at"`
} // Passed

func (u *UserAICredential[T]) Validation() error {
	if u == nil {
		return errors.New("user_ai_credential tidak boleh nil")
	}

	var zero T
	switch any(zero).(type) {
	case string:
		if u.GeminiAPIKeyEnc == nil || strings.TrimSpace(any(*u.GeminiAPIKeyEnc).(string)) == "" {
			return errors.New("gemini_api_key_enc wajib diisi")
		}
	default:

	}

	if u.UserID == uuid.Nil || strings.TrimSpace(u.UserID.String()) == "" {
		return errors.New("user_id wajib diisi")
	}

	if u.Tier == nil || strings.TrimSpace(*u.Tier) == "" {
		return errors.New("tier wajib diisi")
	}
	if u.UpdatedAt == nil || u.UpdatedAt.IsZero() {
		return errors.New("updated_at wajib diisi")
	}

	return nil
}

func (UserAICredential[T]) CoreApiEndpointName() string {
	return "/user-ai-credentials"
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
} // Passed
func (BotSession) CoreApiEndpointName() string {
	return "/bot-sessions"
}

type ConsentLog struct {
	ID        *int64     `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Granted   *bool      `json:"granted"`
	ChangedAt *time.Time `json:"changed_at"`
	IPAddress *string    `json:"ip_address"`
} // Passed
func (ConsentLog) CoreApiEndpointName() string {
	return "/consent-logs"
}

type UserConstraintPrompt struct {
	UserID            uuid.UUID  `json:"user_id"`
	ThreatLevelPrompt *string    `json:"threat_level_prompt"`
	ChatTypePrompt    *string    `json:"chat_type_prompt"`
	TransactionPrompt *string    `json:"transaction_prompt"`
	UpdatedAt         *time.Time `json:"updated_at"`
} // Passed
func (UserConstraintPrompt) CoreApiEndpointName() string {
	return "user-custom-ai-prompts"
}
func (u *UserConstraintPrompt) Validation() error {
	if u == nil {
		return errors.New("user_constraint_prompt tidak boleh nil")
	}

	if u.UserID == uuid.Nil || strings.TrimSpace(u.UserID.String()) == "" {
		return errors.New("user_id wajib diisi")
	}
	if u.ThreatLevelPrompt == nil || strings.TrimSpace(*u.ThreatLevelPrompt) == "" {
		return errors.New("threat_level_prompt wajib diisi")
	}
	if u.ChatTypePrompt == nil || strings.TrimSpace(*u.ChatTypePrompt) == "" {
		return errors.New("chat_type_prompt wajib diisi")
	}
	if u.TransactionPrompt == nil || strings.TrimSpace(*u.TransactionPrompt) == "" {
		return errors.New("transaction_prompt wajib diisi")
	}
	if u.UpdatedAt == nil || u.UpdatedAt.IsZero() {
		return errors.New("updated_at wajib diisi")
	}

	return nil
}

type UserSettings struct {
	UserID                 uuid.UUID       `json:"user_id"`
	CaptureImages          *bool           `json:"capture_images"`
	CaptureDocuments       *bool           `json:"capture_documents"`
	CaptureAudio           *bool           `json:"capture_audio"`
	CaptureVideo           *bool           `json:"capture_video"`
	TrackTransactions      *bool           `json:"track_transactions"`
	MonitoringType         *string         `json:"monitoring_type"`
	ReplyWhenOnline        *bool           `json:"reply_when_online"`
	AutoReplyEnabled       *bool           `json:"auto_reply_enabled"`
	IdlePersonaDescription *string         `json:"idle_persona_description"`
	IdlePersonaStyle       *string         `json:"idle_persona_style"`
	IdlePersonaBoundaries  *string         `json:"idle_persona_boundaries"`
	ThreatSensitivity      *string         `json:"threat_sensitivity"`
	DashboardPreferences   json.RawMessage `json:"dashboard_preferences"`
	CreatedAt              *time.Time      `json:"created_at"`
	UpdatedAt              *time.Time      `json:"updated_at"`
} // Passed
func (UserSettings) CoreApiEndpointName() string {
	return "user-settings"
}
func (u *UserSettings) Validation() error {
	if u == nil {
		return errors.New("user_settings tidak boleh nil")
	}

	if u.UserID == uuid.Nil || strings.TrimSpace(u.UserID.String()) == "" {
		return errors.New("user_id wajib diisi")
	}
	if u.CaptureImages == nil {
		return errors.New("capture_images wajib diisi")
	}
	if u.CaptureDocuments == nil {
		return errors.New("capture_documents wajib diisi")
	}
	if u.CaptureAudio == nil {
		return errors.New("capture_audio wajib diisi")
	}
	if u.CaptureVideo == nil {
		return errors.New("capture_video wajib diisi")
	}
	if u.TrackTransactions == nil {
		return errors.New("track_transactions wajib diisi")
	}
	if u.MonitoringType == nil || strings.TrimSpace(*u.MonitoringType) == "" {
		return errors.New("monitoring_type wajib diisi")
	}
	if u.ReplyWhenOnline == nil {
		return errors.New("reply_when_online wajib diisi")
	}
	if u.AutoReplyEnabled == nil {
		return errors.New("auto_reply_enabled wajib diisi")
	}
	if u.IdlePersonaDescription == nil || strings.TrimSpace(*u.IdlePersonaDescription) == "" {
		return errors.New("idle_persona_description wajib diisi")
	}
	if u.IdlePersonaStyle == nil || strings.TrimSpace(*u.IdlePersonaStyle) == "" {
		return errors.New("idle_persona_style wajib diisi")
	}
	if u.IdlePersonaBoundaries == nil || strings.TrimSpace(*u.IdlePersonaBoundaries) == "" {
		return errors.New("idle_persona_boundaries wajib diisi")
	}
	if u.ThreatSensitivity == nil || strings.TrimSpace(*u.ThreatSensitivity) == "" {
		return errors.New("threat_sensitivity wajib diisi")
	}

	trimmedPrefs := strings.TrimSpace(string(u.DashboardPreferences))
	if trimmedPrefs == "" || trimmedPrefs == "null" || !json.Valid([]byte(trimmedPrefs)) {
		return errors.New("dashboard_preferences wajib diisi dan harus berupa JSON valid")
	}
	var prefsStr string
	if json.Unmarshal([]byte(trimmedPrefs), &prefsStr) == nil && strings.TrimSpace(prefsStr) == "" {
		return errors.New("dashboard_preferences tidak boleh berisi string kosong")
	}

	if u.CreatedAt == nil || u.CreatedAt.IsZero() {
		return errors.New("created_at wajib diisi")
	}
	if u.UpdatedAt == nil || u.UpdatedAt.IsZero() {
		return errors.New("updated_at wajib diisi")
	}

	return nil
}

type PrivacyRelationExclusion struct {
	ID        *int64     `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Relation  *string    `json:"relation"`
	CreatedAt *time.Time `json:"created_at"`
} // Passed
func (PrivacyRelationExclusion) CoreApiEndpointName() string {
	return "privacy-relation-exclusions"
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
} // Passed
func (ChatEntities) CoreApiEndpointName() string {
	return "chat-entities"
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
} // Passed
func (ScheduledChat) CoreApiEndpointName() string {
	return "scheduled-chats"
}

type Transaction struct {
	ID              uuid.UUID  `json:"id"`
	UserID          uuid.UUID  `json:"user_id"`
	Type            *string    `json:"type"`
	Amount          float64    `json:"amount"`
	Currency        *string    `json:"currency"`
	TransactionDate *time.Time `json:"transaction_date"`
	Counterparty    *string    `json:"counterparty"`
	Description     *string    `json:"description"`
	SourceMessageID *string    `json:"source_message_id"`
	SourceMediaID   *uuid.UUID `json:"source_media_id"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
} // Passed
func (Transaction) CoreApiEndpointName() string {
	return "transactions"
}

type UserModelPreference struct {
	UserID           uuid.UUID  `json:"user_id"`
	TextAnalyze      *string    `json:"text_analyze"`
	MediaAnalyze     *string    `json:"media_analyze"`
	SummarizeAnalyze *string    `json:"summarize_analyze"`
	RespondChat      *string    `json:"respond_chat"`
	ContactAnalyze   *string    `json:"contact_analyze"`
	UpdatedAt        *time.Time `json:"updated_at"`
} // Passed
func (UserModelPreference) CoreApiEndpointName() string {
	return "user-model-preference"
}
func (u *UserModelPreference) Validation() error {
	if u == nil {
		return errors.New("user_model_preference tidak boleh nil")
	}

	if u.UserID == uuid.Nil || strings.TrimSpace(u.UserID.String()) == "" {
		return errors.New("user_id wajib diisi")
	}
	if u.TextAnalyze == nil || strings.TrimSpace(*u.TextAnalyze) == "" {
		return errors.New("text_analyze wajib diisi")
	}
	if u.MediaAnalyze == nil || strings.TrimSpace(*u.MediaAnalyze) == "" {
		return errors.New("media_analyze wajib diisi")
	}
	if u.SummarizeAnalyze == nil || strings.TrimSpace(*u.SummarizeAnalyze) == "" {
		return errors.New("summarize_analyze wajib diisi")
	}
	if u.RespondChat == nil || strings.TrimSpace(*u.RespondChat) == "" {
		return errors.New("respond_chat wajib diisi")
	}
	if u.ContactAnalyze == nil || strings.TrimSpace(*u.ContactAnalyze) == "" {
		return errors.New("contact_analyze wajib diisi")
	}
	if u.UpdatedAt == nil || u.UpdatedAt.IsZero() {
		return errors.New("updated_at wajib diisi")
	}

	return nil
}

type ModelRateLimit struct {
	ID        *int64     `json:"id"`
	Model     *string    `json:"model"`
	Tier      *string    `json:"tier"`
	Rpm       *int64     `json:"rpm"`
	Rpd       *int64     `json:"rpd"`
	Tpm       *int64     `json:"tpm"`
	ITpm      *int64     `json:"itpm"`
	RTpm      *int64     `json:"rtpm"`
	UpdatedAt *time.Time `json:"updated_at"`
} // Passed
func (ModelRateLimit) CoreApiEndpointName() string {
	return "model-rate-limit"
}
