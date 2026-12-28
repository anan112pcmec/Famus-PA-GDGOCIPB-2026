package pg_models

import (
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"Murot-pa/core-api/cache"
	"Murot-pa/core-api/helper"
	models_enums "Murot-pa/core-api/internal/enums"
)

// newID membuat UUID v7 (id baru untuk tabel ber-PK uuid).
func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// 1. users
type Users struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Email        *string    `gorm:"column:email;type:citext;not null;uniqueIndex" json:"email"`
	PasswordHash *string    `gorm:"column:password_hash;type:text;not null" json:"password_hash"`
	DisplayName  *string    `gorm:"column:display_name;type:varchar(100)" json:"display_name"`
	PhoneNumber  *string    `gorm:"column:phone_number;type:varchar(20);uniqueIndex" json:"phone_number"`
	CreatedAt    *time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Users) TableName() string { return "users" }
func (u *Users) BeforeCreate(*gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = newID()
	}

	hashedStr := helper.HashPasswordDeterministic(*u.PasswordHash, cache.ServerKeyHMACSHA256)
	u.PasswordHash = &hashedStr
	return nil
}

// 2. auth_sessions
type AuthSession struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index" json:"user_id"`
	Users     *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	IPAddress *string    `gorm:"column:ip_address;type:inet" json:"ip_address"`
	RevokedAt *time.Time `gorm:"column:revoked_at; type:timestamptz" json:"revoked_at"`
	CreatedAt *time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (AuthSession) TableName() string { return "auth_sessions" }
func (a *AuthSession) BeforeCreate(*gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = newID()
	}
	return nil
}

// 3. user_ai_credentials (Gemini key terenkripsi AES-256-GCM; 1:1 dengan users)
type UserAICredential struct {
	UserID          uuid.UUID  `gorm:"column:user_id;type:uuid;primaryKey" json:"user_id"`
	Users           *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	GeminiAPIKeyEnc *[]byte    `gorm:"column:gemini_api_key_enc;type:bytea" json:"gemini_api_key_enc"`
	Tier            *string    `gorm:"column:tier;type:tier_key;not null;default:'FREE'" json:"tier"`
	UpdatedAt       *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserAICredential) TableName() string { return "user_ai_credentials" }
func (u *UserAICredential) BeforeCreate(*gorm.DB) error {
	if u.GeminiAPIKeyEnc == nil {
		return fmt.Errorf("gemini_api_key_enc tidak boleh nil")
	}

	keyBytes, err := hex.DecodeString(cache.ServerKeyAES256GCM)
	if err != nil {
		return fmt.Errorf("server key hex tidak valid: %w", err)
	}

	encrypted, err := helper.EncryptAPIKey(keyBytes, u.UserID, string(*u.GeminiAPIKeyEnc))
	if err != nil {
		fmt.Println("Ini errornya: ", err)
		return err
	}

	u.GeminiAPIKeyEnc = &encrypted
	return nil
}

// 4. bot_sessions
type BotSession struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID             uuid.UUID  `gorm:"column:id_user;type:uuid;not null;index" json:"user_id"`
	Users              *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	PhoneNumber        *string    `gorm:"column:phone_number;type:varchar(20);not null" json:"phone_number"`
	Status             *string    `gorm:"column:status;type:bot_session_status;not null;check:chk_bot_sessions_status,status IN ('PAIRING','PAIRED','CANCELED','UNPAIRED')" json:"status"`
	PairingRequestedAt *time.Time `gorm:"column:pairing_requested_at;type:timestamptz; not null" json:"pairing_requested_at"`
	PairedAt           *time.Time `gorm:"column:paired_at;type:timestamptz; " json:"paired_at"`
	EndedAt            *time.Time `gorm:"column:ended_at;type:timestamptz;" json:"ended_at"`
	CreatedAt          *time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (BotSession) TableName() string { return "bot_sessions" }
func (b *BotSession) BeforeCreate(*gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = newID()
	}
	return nil
}

// 5. consent_logs
type ConsentLog struct {
	ID        *int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index" json:"user_id"`
	Users     *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	Granted   *bool      `gorm:"column:granted;not null" json:"granted"`
	ChangedAt *time.Time `gorm:"column:changed_at;type:timestamptz; not null;default:now()" json:"changed_at"`
	IPAddress *string    `gorm:"column:ip_address;type:inet" json:"ip_address"`
}

func (ConsentLog) TableName() string { return "consent_logs" }

// 6. users_constraint_prompt (1:1 dengan users)
type UserConstraintPrompt struct {
	UserID            uuid.UUID  `gorm:"type:uuid;primaryKey" json:"user_id"`
	Users             *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	ThreatLevelPrompt *string    `gorm:"column:threat_level_threat;type:text" json:"threat_level_prompt"`
	ChatTypePrompt    *string    `gorm:"column:chat_type_prompt;type:text" json:"chat_type_prompt"`
	TransactionPrompt *string    `gorm:"column:transaction_prompt;type:text" json:"transaction_prompt"`
	UpdatedAt         *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserConstraintPrompt) TableName() string { return "users_constraint_prompt" }

// 7. user_settings (1:1 dengan users)
type UserSettings struct {
	UserID                 uuid.UUID      `gorm:"column:user_id;type:uuid;primaryKey" json:"user_id"`
	Users                  *Users         `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	CaptureImages          *bool          `gorm:"column:capture_images;type:bool;not null;default:false" json:"capture_images"`
	CaptureDocuments       *bool          `gorm:"column:capture_documents;type:bool;not null;default:false" json:"capture_documents"`
	CaptureAudio           *bool          `gorm:"column:capture_audio;type:bool;not null;default:false" json:"capture_audio"`
	CaptureVideo           *bool          `gorm:"column:capture_video;type:bool;not null;default:false" json:"capture_video"`
	TrackTransactions      *bool          `gorm:"column:track_transactions;type:bool;not null;default:false" json:"track_transactions"`
	MonitoringType         *string        `gorm:"column:monitoring_type;type:monitoring_type;not null;default:'SAFE_WELL_MONITORING'" json:"monitoring_type"`
	ReplyWhenOnline        *bool          `gorm:"column:reply_when_online;type:bool;not null;default:false" json:"reply_when_online"`
	AutoReplyEnabled       *bool          `gorm:"column:auto_reply_enabled;type:bool;not null;default:false" json:"auto_reply_enabled"`
	IdlePersonaDescription *string        `gorm:"column:idle_persona_description;type:text" json:"idle_persona_description"`
	IdlePersonaStyle       *string        `gorm:"column:idle_persona_style;type:text" json:"idle_persona_style"`
	IdlePersonaBoundaries  *string        `gorm:"column:idle_persona_boundaries;type:text" json:"idle_persona_boundaries"`
	ThreatSensitivity      *string        `gorm:"column:threat_sensitivity;type:threat_level;not null;default:MEDIUM" json:"threat_sensitivity"`
	DashboardPreferences   datatypes.JSON `gorm:"column:dashboard_preferences;type:jsonb;not null;default:'{}'" json:"dashboard_preferences"`
	CreatedAt              *time.Time     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt              *time.Time     `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserSettings) TableName() string { return "user_settings" }

// 8. user_preferred_chat_types (PK gabungan user_id + chat_type)
type UserPreferredChatType struct {
	ID        *int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uuid.UUID  `gorm:"column:user_id;type:uuid" json:"user_id"`
	Users     *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	ChatType  *string    `gorm:"column:chat_type;type:chat_type;" json:"chat_type"`
	Weight    *float64   `gorm:"column:weight;type:numeric(5,2)" json:"weight"`
	UpdatedAt *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserPreferredChatType) TableName() string { return "user_preferred_chat_types" }

// 9. users_preferred_relation_types (PK gabungan user_id + relation_type)
type UserPreferredRelationType struct {
	ID           *int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uuid.UUID  `gorm:"column:user_id;type:uuid" json:"user_id"`
	Users        *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	RelationType *string    `gorm:"column:relation_type;type:relation_label" json:"relation_type"`
	Weight       *float64   `gorm:"column:weight;type:numeric(5,2)" json:"weight"`
	UpdatedAt    *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserPreferredRelationType) TableName() string { return "users_preferred_relation_types" }

// 10. privacy_relation_exclusions (PK gabungan user_id + relation)
type PrivacyRelationExclusion struct {
	ID        *int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uuid.UUID  `gorm:"column:user_id;type:uuid" json:"user_id"`
	Users     *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	Relation  *string    `gorm:"column:relation;type:relation_label" json:"relation"`
	CreatedAt *time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (PrivacyRelationExclusion) TableName() string { return "privacy_relation_exclusions" }

// 11. chat_entities (kontak / grup / komunitas); wa_jid unik per users
type ChatEntities struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID       uuid.UUID  `gorm:"column:user_id;type:uuid;not null;uniqueIndex:uq_chat_entities_Users_jid" json:"user_id"`
	Users        *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	WaJid        *string    `gorm:"column:wa_jid;type:text;not null;uniqueIndex:uq_chat_entities_Users_jid" json:"wa_jid"`
	Kind         *string    `gorm:"column:kind;type:chat_kind" json:"kind"`
	DisplayName  *string    `gorm:"column:display_name;type:text" json:"display_name"`
	Relation     *string    `gorm:"column:relation;type:relation_label" json:"relation"`
	ClassifiedAt *time.Time `gorm:"column:classified_at;type:timestamptz" json:"classified_at"`
	ClassifiedBy *string    `gorm:"column:classified_by;type:entity" json:"classified_by"`
	Nomor        *string    `gorm:"column:nomor;type:varchar(20)" json:"nomor"`
	Awasi        *bool      `gorm:"column:awasi;type:bool;not null;default:true" json:"awasi"`
	CreatedAt    *time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ChatEntities) TableName() string { return "chat_entities" }
func (e *ChatEntities) BeforeCreate(*gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = newID()
	}
	return nil
}

// 12. scheduled_chats
type ScheduledChat struct {
	ID          uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	UserID      uuid.UUID       `gorm:"column:user_id;type:uuid;not null;index" json:"user_id"`
	Users       *Users          `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	TargetJID   *string         `gorm:"column:target_jid;type:text;not null" json:"target_jid"`
	TargetKind  *string         `gorm:"column:target_kind;type:chat_kind" json:"target_kind"`
	MessageText *string         `gorm:"column:message_text;type:text;not null" json:"message_text"`
	ScheduledAt *time.Time      `gorm:"column:scheduled_at;type:timestamptz;not null" json:"scheduled_at"`
	Hari        *pq.StringArray `gorm:"column:hari;type:nama_hari[]" json:"hari"`
	LastTakedAt *time.Time      `gorm:"column:last_taked_at;type:timestamptz" json:"last_taked_at"`
	Nomor       *int            `gorm:"column:nomor" json:"nomor"`
	DisplayName *string         `gorm:"column:display_name;type:text" json:"display_name"`
	Relation    *string         `gorm:"column:relation;type:relation_label" json:"relation"`
	CreatedAt   *time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   *time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ScheduledChat) TableName() string { return "scheduled_chats" }
func (s *ScheduledChat) BeforeCreate(*gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = newID()
	}
	return nil
}

// 13. transactions
type Transaction struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID          uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index" json:"user_id"`
	Users           *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	Type            *string    `gorm:"column:type;type:transaction_type" json:"type"`
	Amount          float64    `gorm:"column:amount;type:numeric(18,2);not null;check:chk_transactions_amount,amount > 0" json:"amount"`
	Currency        *string    `gorm:"column:currency;type:char(10);not null;default:IDR" json:"currency"`
	TransactionDate *time.Time `gorm:"column:transaction_date;type:date;not null;default:now()" json:"transaction_date"`
	Counterparty    *string    `gorm:"column:counterparty;type:varchar(200)" json:"counterparty"`
	Description     *string    `gorm:"column:description;type:text" json:"description"`
	SourceMessageID *string    `gorm:"column:source_message_id;type:text" json:"source_message_id"`
	SourceMediaID   *uuid.UUID `gorm:"column:source_media_id;type:uuid" json:"source_media_id"`
	CreatedAt       *time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Transaction) TableName() string { return "transactions" }
func (t *Transaction) BeforeCreate(*gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = newID()
	}
	return nil
}

// Baru: user_models_preference
type UserModelPreference struct {
	UserID           uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index" json:"user_id"`
	Users            *Users     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	TextAnalyze      *string    `gorm:"column:text_analyze;type:model;not null;default:'gemma-3-27b-it'" json:"text_analyze"`
	MediaAnalyze     *string    `gorm:"column:media_analyze;type:model;not null;default:'gemini-3.5-flash-lite'" json:"media_analyze"`
	SummarizeAnalyze *string    `gorm:"column:summarize_analyze;type:model;not null;default:'gemini-3.8-flash'" json:"summarize_analyze"`
	RespondChat      *string    `gorm:"column:respond_chat;type:model;not null;default:'gemma-4-26b-a4b-it'" json:"respond_chat"`
	ContactAnalyze   *string    `gorm:"column:contact_analyze;type:model;not null;default:'gemma-4-31b-it'" json:"contact_analyze"`
	UpdatedAt        *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserModelPreference) TableName() string { return "user_model_preference" }
func (u *UserModelPreference) BeforeCreate(*gorm.DB) error {
	if !models_enums.ModelCheck(*u.TextAnalyze) || !models_enums.ModelCheck(*u.MediaAnalyze) || !models_enums.ModelCheck(*u.SummarizeAnalyze) {
		return fmt.Errorf("Gagal tipe model ada yang tidak sesuai")
	}
	return nil
}

// Baru: model_rate_limit
type ModelRateLimit struct {
	ID        *int64     `gorm:"primaryKey;autoIncrement;" json:"id"`
	Model     *string    `gorm:"column:model;type:model;not null;uniqueIndex:idx_model_tier" json:"model"`
	Tier      *string    `gorm:"column:tier;type:tier_key;not null;uniqueIndex:idx_model_tier" json:"tier"`
	Rpm       *int64     `gorm:"column:rpm;type:int8;not null" json:"rpm"`
	Rpd       *int64     `gorm:"column:rpd;type:int8;not null" json:"rpd"`
	Tpm       *int64     `gorm:"column:tpm;type:int8;not null" json:"tpm"`
	ITpm      *int64     `gorm:"column:itpm;type:int8;not null;default:0" json:"itpm"`
	RTpm      *int64     `gorm:"column:rtpm;type:int8;not null;default:0" json:"rtpm"`
	UpdatedAt *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ModelRateLimit) TableName() string {
	return "model_rate_limit"
}

func (m *ModelRateLimit) BeforeCreate(*gorm.DB) error {
	if m.Model == nil || m.Tier == nil || m.Rpm == nil || m.Rpd == nil || m.Tpm == nil {
		return fmt.Errorf("Gagal data kosong")
	}
	if !models_enums.ModelCheck(*m.Model) || !models_enums.TierKeyCheck(*m.Tier) || *m.Rpm == 0 || *m.Rpd == 0 || *m.Tpm == 0 {
		return fmt.Errorf("Gagal data tidak valid")
	}

	return nil
}
