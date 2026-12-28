package pg_models

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"Murot-pa/core-api/cache"
	"Murot-pa/core-api/helper"
	models_enums "Murot-pa/core-api/internal/enums"
)

// STATUS CREATED
// STATUS NOT FOUND
// STATUS OK
// STATUS BAD REQUEST
// STATUS INTERNAL SERVER ERROR

// --- 1. Users ---

func (u *Users) Create(ctx context.Context, db *gorm.DB) int {
	if u.PasswordHash == nil || *u.PasswordHash == "" {
		return http.StatusBadRequest
	}

	if err := db.WithContext(ctx).Create(u).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}
func (u *Users) Read(ctx context.Context, db *gorm.DB, limit int) (int, []Users) {
	if u == nil || (u.ID == uuid.Nil &&
		(u.Email == nil || *u.Email == "") &&
		(u.PasswordHash == nil || *u.PasswordHash == "") &&
		(u.DisplayName == nil || *u.DisplayName == "") &&
		(u.PhoneNumber == nil || *u.PhoneNumber == "")) {
		return http.StatusBadRequest, nil
	}

	var users []Users
	tx := db.WithContext(ctx).Model(&Users{}).Where(u).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}

	if err := tx.Scan(&users).Error; err != nil {
		return dbErrStatus(err), nil
	}

	if len(users) == 0 {
		return http.StatusNotFound, nil
	}

	return http.StatusOK, users
}
func (u *Users) Update(ctx context.Context, db *gorm.DB) int {
	if u.ID == uuid.Nil {
		return http.StatusBadRequest
	}

	updates := make(map[string]any, 4)
	if u.Email != nil {
		updates["email"] = *u.Email
	}
	if u.PasswordHash != nil {
		updates["password_hash"] = helper.HashPasswordDeterministic(*u.PasswordHash, cache.ServerKeyHMACSHA256)
	}
	if u.DisplayName != nil {
		updates["display_name"] = *u.DisplayName
	}
	if u.PhoneNumber != nil {
		updates["phone_number"] = *u.PhoneNumber
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}

	tx := db.WithContext(ctx).Model(&Users{}).Where("id = ?", u.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}

	return http.StatusOK
}

func (u *Users) Delete(ctx context.Context, db *gorm.DB) int {
	if u.ID == uuid.Nil {
		return http.StatusBadRequest
	}

	tx := db.WithContext(ctx).Where("id = ?", u.ID).Delete(&Users{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}

	return http.StatusOK
}

// --- 2. AuthSession ---

func (a *AuthSession) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(a).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (a *AuthSession) Read(ctx context.Context, db *gorm.DB, limit int) (int, []AuthSession) {
	if a == nil || (a.ID == uuid.Nil &&
		a.UserID == uuid.Nil &&
		(a.IPAddress == nil || *a.IPAddress == "") &&
		(a.RevokedAt == nil || a.RevokedAt.IsZero()) &&
		(a.CreatedAt == nil || a.CreatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var sessions []AuthSession
	tx := db.WithContext(ctx).Model(&AuthSession{}).Where(a).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&sessions).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(sessions) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, sessions
}

func (a *AuthSession) Update(ctx context.Context, db *gorm.DB) int {
	if a.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 3)
	if a.UserID != uuid.Nil {
		updates["user_id"] = a.UserID
	}
	if a.IPAddress != nil {
		updates["ip_address"] = *a.IPAddress
	}
	if a.RevokedAt != nil {
		updates["revoked_at"] = *a.RevokedAt
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&AuthSession{}).Where("id = ?", a.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (a *AuthSession) Delete(ctx context.Context, db *gorm.DB) int {
	if a.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("id = ?", a.ID).Delete(&AuthSession{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 3. UserAICredential ---

func (u *UserAICredential) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(u).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (u *UserAICredential) Read(ctx context.Context, db *gorm.DB, limit int) (int, []UserAICredential) {
	if u == nil || (u.UserID == uuid.Nil &&
		(u.GeminiAPIKeyEnc == nil || len(*u.GeminiAPIKeyEnc) == 0) &&
		(u.Tier == nil || *u.Tier == "") &&
		(u.UpdatedAt == nil || u.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}
	var creds []UserAICredential

	key32, err := hex.DecodeString(cache.ServerKeyAES256GCM)
	if err != nil || len(key32) != 32 {
		return http.StatusInternalServerError, nil
	}

	tx := db.WithContext(ctx).Model(&UserAICredential{}).Where(u).Order(clause.OrderByColumn{Column: clause.Column{Name: "updated_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&creds).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(creds) == 0 {
		return http.StatusNotFound, nil
	}

	var wg sync.WaitGroup
	for i, v := range creds {
		if v.GeminiAPIKeyEnc == nil {
			continue
		}
		wg.Add(1)
		go func(idx int, item UserAICredential) {
			defer wg.Done()
			decrypted, err := helper.DecryptAPIKey(key32, item.UserID, *item.GeminiAPIKeyEnc)
			if err != nil {
				fmt.Println("Decrypt error:", err)
				return
			}
			dec := []byte(decrypted)
			creds[idx].GeminiAPIKeyEnc = &dec
		}(i, v)
	}
	wg.Wait()

	return http.StatusOK, creds
}

func (u *UserAICredential) Update(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}

	updates := make(map[string]any, 2)
	if u.GeminiAPIKeyEnc != nil {
		key32, err := hex.DecodeString(cache.ServerKeyAES256GCM)
		if err != nil || len(key32) != 32 {
			return http.StatusInternalServerError
		}

		encrypted, err := helper.EncryptAPIKey(key32, u.UserID, string(*u.GeminiAPIKeyEnc))
		if err != nil {
			return http.StatusInternalServerError
		}
		updates["gemini_api_key_enc"] = encrypted
	}
	if u.Tier != nil && models_enums.TierKeyCheck(*u.Tier) {
		updates["tier"] = *u.Tier
	}
	if len(updates) == 0 {
		return http.StatusBadRequest
	}

	tx := db.WithContext(ctx).Model(&UserAICredential{}).Where("user_id = ?", u.UserID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (u *UserAICredential) Delete(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("user_id = ?", u.UserID).Delete(&UserAICredential{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 4. BotSession ---

func (b *BotSession) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(b).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (b *BotSession) Read(ctx context.Context, db *gorm.DB, limit int) (int, []BotSession) {
	if b == nil || (b.ID == uuid.Nil &&
		b.UserID == uuid.Nil &&
		(b.PhoneNumber == nil || *b.PhoneNumber == "") &&
		(b.Status == nil || *b.Status == "") &&
		(b.PairingRequestedAt == nil || b.PairingRequestedAt.IsZero()) &&
		(b.PairedAt == nil || b.PairedAt.IsZero()) &&
		(b.EndedAt == nil || b.EndedAt.IsZero()) &&
		(b.CreatedAt == nil || b.CreatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var sessions []BotSession
	tx := db.WithContext(ctx).Model(&BotSession{}).Where(b).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&sessions).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(sessions) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, sessions
}

func (b *BotSession) Update(ctx context.Context, db *gorm.DB) int {
	if b.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 6)
	if b.UserID != uuid.Nil {
		updates["id_user"] = b.UserID
	}
	if b.PhoneNumber != nil {
		updates["phone_number"] = *b.PhoneNumber
	}
	if b.Status != nil {
		updates["status"] = *b.Status
	}
	if b.PairingRequestedAt != nil {
		updates["pairing_requested_at"] = *b.PairingRequestedAt
	}
	if b.PairedAt != nil {
		updates["paired_at"] = *b.PairedAt
	}
	if b.EndedAt != nil {
		updates["ended_at"] = *b.EndedAt
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&BotSession{}).Where("id = ?", b.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (b *BotSession) Delete(ctx context.Context, db *gorm.DB) int {
	if b.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("id = ?", b.ID).Delete(&BotSession{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 5. ConsentLog ---

func (c *ConsentLog) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(c).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (c *ConsentLog) Read(ctx context.Context, db *gorm.DB, limit int) (int, []ConsentLog) {
	if c == nil || ((c.ID == nil || *c.ID == 0) &&
		c.UserID == uuid.Nil &&
		c.Granted == nil &&
		(c.ChangedAt == nil || c.ChangedAt.IsZero()) &&
		(c.IPAddress == nil || *c.IPAddress == "")) {
		return http.StatusBadRequest, nil
	}

	var logs []ConsentLog
	tx := db.WithContext(ctx).Model(&ConsentLog{}).Where(c)
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&logs).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(logs) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, logs
}

func (c *ConsentLog) Update(ctx context.Context, db *gorm.DB) int {
	if c.ID == nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 4)
	if c.UserID != uuid.Nil {
		updates["user_id"] = c.UserID
	}
	if c.Granted != nil {
		updates["granted"] = *c.Granted
	}
	if c.ChangedAt != nil {
		updates["changed_at"] = *c.ChangedAt
	}
	if c.IPAddress != nil {
		updates["ip_address"] = *c.IPAddress
	}
	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&ConsentLog{}).Where("id = ?", *c.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (c *ConsentLog) Delete(ctx context.Context, db *gorm.DB) int {
	if c.ID == nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("id = ?", *c.ID).Delete(&ConsentLog{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 6. UserConstraintPrompt ---

func (u *UserConstraintPrompt) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(u).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (u *UserConstraintPrompt) Read(ctx context.Context, db *gorm.DB, limit int) (int, []UserConstraintPrompt) {
	if u == nil || (u.UserID == uuid.Nil &&
		(u.ThreatLevelPrompt == nil || *u.ThreatLevelPrompt == "") &&
		(u.ChatTypePrompt == nil || *u.ChatTypePrompt == "") &&
		(u.TransactionPrompt == nil || *u.TransactionPrompt == "") &&
		(u.UpdatedAt == nil || u.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var prompts []UserConstraintPrompt
	tx := db.WithContext(ctx).Model(&UserConstraintPrompt{}).Where(u).Order(clause.OrderByColumn{Column: clause.Column{Name: "updated_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&prompts).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(prompts) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, prompts
}

func (u *UserConstraintPrompt) Update(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 3)
	if u.ThreatLevelPrompt != nil {
		updates["threat_level_threat"] = *u.ThreatLevelPrompt
	}
	if u.ChatTypePrompt != nil {
		updates["chat_type_prompt"] = *u.ChatTypePrompt
	}
	if u.TransactionPrompt != nil {
		updates["transaction_prompt"] = *u.TransactionPrompt
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&UserConstraintPrompt{}).Where("user_id = ?", u.UserID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (u *UserConstraintPrompt) Delete(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("user_id = ?", u.UserID).Delete(&UserConstraintPrompt{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 7. UserSettings ---

func (u *UserSettings) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(u).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (u *UserSettings) Read(ctx context.Context, db *gorm.DB, limit int) (int, []UserSettings) {
	if u == nil || (u.UserID == uuid.Nil &&
		u.CaptureImages == nil &&
		u.CaptureDocuments == nil &&
		u.CaptureAudio == nil &&
		u.CaptureVideo == nil &&
		u.TrackTransactions == nil &&
		(u.MonitoringType == nil || *u.MonitoringType == "") &&
		u.ReplyWhenOnline == nil &&
		u.AutoReplyEnabled == nil &&
		(u.IdlePersonaDescription == nil || *u.IdlePersonaDescription == "") &&
		(u.IdlePersonaStyle == nil || *u.IdlePersonaStyle == "") &&
		(u.IdlePersonaBoundaries == nil || *u.IdlePersonaBoundaries == "") &&
		(u.ThreatSensitivity == nil || *u.ThreatSensitivity == "") &&
		len(u.DashboardPreferences) == 0 &&
		(u.CreatedAt == nil || u.CreatedAt.IsZero()) &&
		(u.UpdatedAt == nil || u.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var settings []UserSettings
	tx := db.WithContext(ctx).Model(&UserSettings{}).Where(u).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&settings).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(settings) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, settings
}

func (u *UserSettings) Update(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 13)
	if u.CaptureImages != nil {
		updates["capture_images"] = *u.CaptureImages
	}
	if u.CaptureDocuments != nil {
		updates["capture_documents"] = *u.CaptureDocuments
	}
	if u.CaptureAudio != nil {
		updates["capture_audio"] = *u.CaptureAudio
	}
	if u.CaptureVideo != nil {
		updates["capture_video"] = *u.CaptureVideo
	}
	if u.TrackTransactions != nil {
		updates["track_transactions"] = *u.TrackTransactions
	}
	if u.MonitoringType != nil {
		updates["monitoring_type"] = *u.MonitoringType
	}
	if u.ReplyWhenOnline != nil {
		updates["reply_when_online"] = *u.ReplyWhenOnline
	}
	if u.AutoReplyEnabled != nil {
		updates["auto_reply_enabled"] = *u.AutoReplyEnabled
	}
	if u.IdlePersonaDescription != nil {
		updates["idle_persona_description"] = *u.IdlePersonaDescription
	}
	if u.IdlePersonaStyle != nil {
		updates["idle_persona_style"] = *u.IdlePersonaStyle
	}
	if u.IdlePersonaBoundaries != nil {
		updates["idle_persona_boundaries"] = *u.IdlePersonaBoundaries
	}
	if u.ThreatSensitivity != nil {
		updates["threat_sensitivity"] = *u.ThreatSensitivity
	}
	if len(u.DashboardPreferences) > 0 {
		updates["dashboard_preferences"] = u.DashboardPreferences
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&UserSettings{}).Where("user_id = ?", u.UserID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (u *UserSettings) Delete(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("user_id = ?", u.UserID).Delete(&UserSettings{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 8. UserPreferredChatType ---

func (u *UserPreferredChatType) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(u).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (u *UserPreferredChatType) Read(ctx context.Context, db *gorm.DB, limit int) (int, []UserPreferredChatType) {
	if u == nil || ((u.ID == nil || *u.ID == 0) &&
		u.UserID == uuid.Nil &&
		(u.ChatType == nil || *u.ChatType == "") &&
		u.Weight == nil &&
		(u.UpdatedAt == nil || u.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var prefs []UserPreferredChatType
	tx := db.WithContext(ctx).Model(&UserPreferredChatType{}).Where(u).Order(clause.OrderByColumn{Column: clause.Column{Name: "updated_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&prefs).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(prefs) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, prefs
}

func (u *UserPreferredChatType) Update(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil || u.ChatType == nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 1)
	if u.Weight != nil {
		updates["weight"] = *u.Weight
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&UserPreferredChatType{}).
		Where("user_id = ? AND chat_type = ?", u.UserID, *u.ChatType).
		Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (u *UserPreferredChatType) Delete(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil || u.ChatType == nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).
		Where("user_id = ? AND chat_type = ?", u.UserID, *u.ChatType).
		Delete(&UserPreferredChatType{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 9. UserPreferredRelationType ---

func (u *UserPreferredRelationType) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(u).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (u *UserPreferredRelationType) Read(ctx context.Context, db *gorm.DB, limit int) (int, []UserPreferredRelationType) {
	if u == nil || ((u.ID == nil || *u.ID == 0) &&
		u.UserID == uuid.Nil &&
		(u.RelationType == nil || *u.RelationType == "") &&
		u.Weight == nil &&
		(u.UpdatedAt == nil || u.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var prefs []UserPreferredRelationType
	tx := db.WithContext(ctx).Model(&UserPreferredRelationType{}).Where(u).Order(clause.OrderByColumn{Column: clause.Column{Name: "updated_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&prefs).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(prefs) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, prefs
}

func (u *UserPreferredRelationType) Update(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil || u.RelationType == nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 1)
	if u.Weight != nil {
		updates["weight"] = *u.Weight
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&UserPreferredRelationType{}).
		Where("user_id = ? AND relation_type = ?", u.UserID, *u.RelationType).
		Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (u *UserPreferredRelationType) Delete(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil || u.RelationType == nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).
		Where("user_id = ? AND relation_type = ?", u.UserID, *u.RelationType).
		Delete(&UserPreferredRelationType{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 10. PrivacyRelationExclusion ---

func (p *PrivacyRelationExclusion) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(p).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (p *PrivacyRelationExclusion) Read(ctx context.Context, db *gorm.DB, limit int) (int, []PrivacyRelationExclusion) {
	if p == nil || ((p.ID == nil || *p.ID == 0) &&
		p.UserID == uuid.Nil &&
		(p.Relation == nil || *p.Relation == "") &&
		(p.CreatedAt == nil || p.CreatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var exclusions []PrivacyRelationExclusion
	tx := db.WithContext(ctx).Model(&PrivacyRelationExclusion{}).Where(p).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&exclusions).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(exclusions) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, exclusions
}

func (p *PrivacyRelationExclusion) Update(ctx context.Context, db *gorm.DB) int {
	if p.UserID == uuid.Nil || p.Relation == nil {
		return http.StatusBadRequest
	}
	if p.CreatedAt == nil {
		return http.StatusBadRequest
	}
	updates := map[string]any{}
	tx := db.WithContext(ctx).Model(&PrivacyRelationExclusion{}).
		Where("user_id = ? AND relation = ?", p.UserID, *p.Relation).
		Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (p *PrivacyRelationExclusion) Delete(ctx context.Context, db *gorm.DB) int {
	if p.UserID == uuid.Nil || p.Relation == nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).
		Where("user_id = ? AND relation = ?", p.UserID, *p.Relation).
		Delete(&PrivacyRelationExclusion{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 11. ChatEntities ---

func (e *ChatEntities) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(e).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (e *ChatEntities) Read(ctx context.Context, db *gorm.DB, limit int) (int, []ChatEntities) {

	if e == nil || (e.ID == uuid.Nil &&
		e.UserID == uuid.Nil &&
		(e.WaJid == nil || *e.WaJid == "") &&
		(e.Kind == nil || *e.Kind == "") &&
		(e.DisplayName == nil || *e.DisplayName == "") &&
		(e.Relation == nil || *e.Relation == "") &&
		(e.ClassifiedAt == nil || e.ClassifiedAt.IsZero()) &&
		(e.ClassifiedBy == nil || *e.ClassifiedBy == "") &&
		(e.Nomor == nil || *e.Nomor == "") &&
		e.Awasi == nil &&
		(e.CreatedAt == nil || e.CreatedAt.IsZero()) &&
		(e.UpdatedAt == nil || e.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var entities []ChatEntities
	tx := db.WithContext(ctx).Model(&ChatEntities{}).Where(e).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&entities).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(entities) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, entities
}

func (e *ChatEntities) Update(ctx context.Context, db *gorm.DB) int {
	if e.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 9)
	if e.UserID != uuid.Nil {
		updates["user_id"] = e.UserID
	}
	if e.WaJid != nil {
		updates["wa_jid"] = *e.WaJid
	}
	if e.Kind != nil {
		updates["kind"] = *e.Kind
	}
	if e.DisplayName != nil {
		updates["display_name"] = *e.DisplayName
	}
	if e.Relation != nil {
		updates["relation"] = *e.Relation
	}
	if e.ClassifiedAt != nil {
		updates["classified_at"] = *e.ClassifiedAt
	}
	if e.ClassifiedBy != nil {
		updates["classified_by"] = *e.ClassifiedBy
	}
	if e.Nomor != nil {
		updates["nomor"] = *e.Nomor
	}
	if e.Awasi != nil {
		updates["awasi"] = *e.Awasi
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&ChatEntities{}).Where("id = ?", e.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (e *ChatEntities) Delete(ctx context.Context, db *gorm.DB) int {
	if e.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("id = ?", e.ID).Delete(&ChatEntities{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 12. ScheduledChat ---

func (s *ScheduledChat) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(s).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (s *ScheduledChat) Read(ctx context.Context, db *gorm.DB, limit int) (int, []ScheduledChat) {
	if s == nil || (s.ID == uuid.Nil &&
		s.UserID == uuid.Nil &&
		(s.TargetJID == nil || *s.TargetJID == "") &&
		(s.TargetKind == nil || *s.TargetKind == "") &&
		(s.MessageText == nil || *s.MessageText == "") &&
		(s.ScheduledAt == nil || s.ScheduledAt.IsZero()) &&
		(s.Hari == nil || len(*s.Hari) == 0) &&
		(s.LastTakedAt == nil || s.LastTakedAt.IsZero()) &&
		(s.Nomor == nil || *s.Nomor == 0) &&
		(s.DisplayName == nil || *s.DisplayName == "") &&
		(s.Relation == nil || *s.Relation == "") &&
		(s.CreatedAt == nil || s.CreatedAt.IsZero()) &&
		(s.UpdatedAt == nil || s.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}
	var chats []ScheduledChat
	tx := db.WithContext(ctx).Model(&ScheduledChat{}).Where(s).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&chats).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(chats) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, chats
}

func (s *ScheduledChat) Update(ctx context.Context, db *gorm.DB) int {
	if s.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 10)
	if s.UserID != uuid.Nil {
		updates["user_id"] = s.UserID
	}
	if s.TargetJID != nil {
		updates["target_jid"] = *s.TargetJID
	}
	if s.TargetKind != nil {
		updates["target_kind"] = *s.TargetKind
	}
	if s.MessageText != nil {
		updates["message_text"] = *s.MessageText
	}
	if s.ScheduledAt != nil {
		updates["scheduled_at"] = *s.ScheduledAt
	}
	if s.Hari != nil {
		updates["hari"] = *s.Hari
	}
	if s.LastTakedAt != nil {
		updates["last_taked_at"] = *s.LastTakedAt
	}
	if s.Nomor != nil {
		updates["nomor"] = *s.Nomor
	}
	if s.DisplayName != nil {
		updates["display_name"] = *s.DisplayName
	}
	if s.Relation != nil {
		updates["relation"] = *s.Relation
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&ScheduledChat{}).Where("id = ?", s.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (s *ScheduledChat) Delete(ctx context.Context, db *gorm.DB) int {
	if s.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("id = ?", s.ID).Delete(&ScheduledChat{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- 13. Transaction ---

func (t *Transaction) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(t).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (t *Transaction) Read(ctx context.Context, db *gorm.DB, limit int) (int, []Transaction) {
	if t == nil || (t.ID == uuid.Nil &&
		t.UserID == uuid.Nil &&
		(t.Type == nil || *t.Type == "") &&
		t.Amount == 0 &&
		(t.Currency == nil || *t.Currency == "") &&
		(t.TransactionDate == nil || t.TransactionDate.IsZero()) &&
		(t.Counterparty == nil || *t.Counterparty == "") &&
		(t.Description == nil || *t.Description == "") &&
		(t.SourceMessageID == nil || *t.SourceMessageID == "") &&
		(t.SourceMediaID == nil || *t.SourceMediaID == uuid.Nil) &&
		(t.CreatedAt == nil || t.CreatedAt.IsZero()) &&
		(t.UpdatedAt == nil || t.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var txs []Transaction
	tx := db.WithContext(ctx).Model(&Transaction{}).Where(t).Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&txs).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(txs) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, txs
}

func (t *Transaction) Update(ctx context.Context, db *gorm.DB) int {
	if t.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 9)
	if t.UserID != uuid.Nil {
		updates["user_id"] = t.UserID
	}
	if t.Type != nil {
		updates["type"] = *t.Type
	}
	if t.Amount != 0 {
		updates["amount"] = t.Amount
	}
	if t.Currency != nil {
		updates["currency"] = *t.Currency
	}
	if t.TransactionDate != nil {
		updates["transaction_date"] = *t.TransactionDate
	}
	if t.Counterparty != nil {
		updates["counterparty"] = *t.Counterparty
	}
	if t.Description != nil {
		updates["description"] = *t.Description
	}
	if t.SourceMessageID != nil {
		updates["source_message_id"] = *t.SourceMessageID
	}
	if t.SourceMediaID != nil {
		updates["source_media_id"] = *t.SourceMediaID
	}

	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&Transaction{}).Where("id = ?", t.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (t *Transaction) Delete(ctx context.Context, db *gorm.DB) int {
	if t.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("id = ?", t.ID).Delete(&Transaction{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- BARU: 14. User Model Preference---

func (u *UserModelPreference) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(u).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (u *UserModelPreference) Read(ctx context.Context, db *gorm.DB, limit int) (int, []UserModelPreference) {
	if u == nil || (u.UserID == uuid.Nil &&
		(u.TextAnalyze == nil || *u.TextAnalyze == "") &&
		(u.MediaAnalyze == nil || *u.MediaAnalyze == "") &&
		(u.SummarizeAnalyze == nil || *u.SummarizeAnalyze == "") &&
		(u.RespondChat == nil || *u.RespondChat == "") &&
		(u.ContactAnalyze == nil || *u.ContactAnalyze == "") &&
		(u.UpdatedAt == nil || u.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var txs []UserModelPreference
	tx := db.WithContext(ctx).Model(&UserModelPreference{}).Where(u).Order(clause.OrderByColumn{Column: clause.Column{Name: "updated_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&txs).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(txs) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, txs
}

func (u *UserModelPreference) Update(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 4)
	if u.TextAnalyze != nil && models_enums.ModelCheck(*u.TextAnalyze) {
		updates["text_analyze"] = *u.TextAnalyze
	}
	if u.MediaAnalyze != nil && models_enums.ModelCheck(*u.MediaAnalyze) {
		updates["media_analyze"] = *u.MediaAnalyze
	}
	if u.SummarizeAnalyze != nil && models_enums.ModelCheck(*u.SummarizeAnalyze) {
		updates["summarize_analyze"] = *u.SummarizeAnalyze
	}
	if u.RespondChat != nil && models_enums.ModelCheck(*u.RespondChat) {
		updates["respond_chat"] = *u.RespondChat
	}
	if u.ContactAnalyze != nil && models_enums.ModelCheck(*u.ContactAnalyze) {
		updates["contact_analyze"] = *u.ContactAnalyze
	}
	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&UserModelPreference{}).Where("user_id = ?", u.UserID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (u *UserModelPreference) Delete(ctx context.Context, db *gorm.DB) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("user_id = ?", u.UserID).Delete(&UserModelPreference{})
	if tx.Error != nil {
		return http.StatusInternalServerError
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// --- BARU: 15. model_rate_limit ---

func (m *ModelRateLimit) Create(ctx context.Context, db *gorm.DB) int {
	if err := db.WithContext(ctx).Create(m).Error; err != nil {
		return dbErrStatus(err)
	}
	return http.StatusCreated
}

func (m *ModelRateLimit) Read(ctx context.Context, db *gorm.DB, limit int) (int, []ModelRateLimit) {
	if m == nil || ((m.ID == nil || *m.ID == 0) &&
		(m.Model == nil || *m.Model == "") &&
		(m.Tier == nil || *m.Tier == "") &&
		(m.Rpm == nil || *m.Rpm == 0) &&
		(m.Rpd == nil || *m.Rpd == 0) &&
		(m.Tpm == nil || *m.Tpm == 0) &&
		(m.ITpm == nil || *m.ITpm == 0) &&
		(m.RTpm == nil || *m.RTpm == 0) &&
		(m.UpdatedAt == nil || m.UpdatedAt.IsZero())) {
		return http.StatusBadRequest, nil
	}

	var txs []ModelRateLimit
	tx := db.WithContext(ctx).Model(&ModelRateLimit{}).Where(m).Order(clause.OrderByColumn{Column: clause.Column{Name: "updated_at"}, Desc: true})
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Scan(&txs).Error; err != nil {
		return dbErrStatus(err), nil
	}
	if len(txs) == 0 {
		return http.StatusNotFound, nil
	}
	return http.StatusOK, txs
}

func (m *ModelRateLimit) Update(ctx context.Context, db *gorm.DB) int {
	if m.ID == nil || *m.ID == 0 {
		return http.StatusBadRequest
	}
	updates := make(map[string]any, 5)
	if m.Model != nil && models_enums.ModelCheck(*m.Model) {
		updates["model"] = *m.Model
	}
	if m.Tier != nil && models_enums.TierKeyCheck(*m.Tier) {
		updates["tier"] = *m.Tier
	}
	if m.Rpm != nil && *m.Rpm > 0 {
		updates["rpm"] = *m.Rpm
	}
	if m.Rpd != nil && *m.Rpd > 0 {
		updates["rpd"] = *m.Rpd
	}
	if m.Tpm != nil && *m.Tpm > 0 {
		updates["tpm"] = *m.Tpm
	}
	if m.ITpm != nil && *m.ITpm > 0 {
		updates["itpm"] = *m.ITpm
	}
	if m.RTpm != nil && *m.RTpm > 0 {
		updates["rtpm"] = *m.RTpm
	}
	if len(updates) == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Model(&ModelRateLimit{}).Where("id = ?", *m.ID).Updates(updates)
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func (m *ModelRateLimit) Delete(ctx context.Context, db *gorm.DB) int {
	if m.ID == nil || *m.ID == 0 {
		return http.StatusBadRequest
	}
	tx := db.WithContext(ctx).Where("id = ?", *m.ID).Delete(&ModelRateLimit{})
	if tx.Error != nil {
		return dbErrStatus(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return http.StatusNotFound
	}
	return http.StatusOK
}
