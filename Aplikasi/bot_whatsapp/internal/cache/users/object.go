package users_cache

import (
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	"Murot-pa/bot-whatsapp/internal/helper"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type UserData struct {
	Mutex             sync.RWMutex
	Users             *pg_models.Users
	Settings          *pg_models.UserSettings
	ConstraintPrompt  *pg_models.UserConstraintPrompt
	ChatEntities      map[string]*pg_models.ChatEntities
	ScheduledChats    map[string]*pg_models.ScheduledChat
	AICredential      *pg_models.UserAICredential[string]
	ModelPreference   *pg_models.UserModelPreference
	PrivacyExclusions map[int64]*pg_models.PrivacyRelationExclusion
	Delete            chan<- string
	Websocket         Conn
}

func (u *UserData) PutUsers(user *pg_models.Users) int {
	if u == nil {
		log.Printf("[UserData.PutUsers] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if u.Users != nil {
		log.Printf("[UserData.PutUsers] error: conflict, user already exists (existing_user_id=%s, incoming_user=%+v)", u.Users.ID, user)
		return http.StatusConflict
	}

	if user == nil || user.ID == uuid.Nil {
		log.Printf("[UserData.PutUsers] error: bad request, invalid user or nil ID (user=%+v)", user)
		return http.StatusBadRequest
	}

	u.Users = user
	return http.StatusOK
}

func (u *UserData) UpdateUsers(user *pg_models.Users) int {
	if u == nil {
		log.Printf("[UserData.UpdateUsers] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if user == nil || user.ID == uuid.Nil {
		log.Printf("[UserData.UpdateUsers] error: bad request, invalid user or nil ID (user=%+v)", user)
		return http.StatusBadRequest
	}

	if u.Users == nil || u.Users.ID != user.ID {
		var existingID uuid.UUID
		if u.Users != nil {
			existingID = u.Users.ID
		}
		log.Printf("[UserData.UpdateUsers] error: not acceptable, user mismatch (existing_user_id=%s, incoming_user_id=%s)", existingID, user.ID)
		return http.StatusNotAcceptable
	}

	if user.Email != nil && strings.TrimSpace(*user.Email) != "" {
		u.Users.Email = user.Email
	}

	if user.PasswordHash != nil && strings.TrimSpace(*user.PasswordHash) != "" {
		u.Users.PasswordHash = user.PasswordHash
	}

	if user.DisplayName != nil && strings.TrimSpace(*user.DisplayName) != "" {
		u.Users.DisplayName = user.DisplayName
	}

	if user.PhoneNumber != nil && strings.TrimSpace(*user.PhoneNumber) != "" {
		u.Users.PhoneNumber = user.PhoneNumber
	}

	return http.StatusOK
}

func (u *UserData) DeleteUsers(id uuid.UUID) int {
	if u == nil {
		log.Printf("[UserData.DeleteUsers] error: UserData receiver is nil (target_id=%s)", id)
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if id == uuid.Nil {
		log.Printf("[UserData.DeleteUsers] error: bad request, user ID is nil")
		return http.StatusBadRequest
	}

	if u.Users == nil || u.Users.ID != id {
		var existingID uuid.UUID
		if u.Users != nil {
			existingID = u.Users.ID
		}
		log.Printf("[UserData.DeleteUsers] error: not acceptable, user mismatch (existing_user_id=%s, target_id=%s)", existingID, id)
		return http.StatusNotAcceptable
	}

	u.Users = nil
	return http.StatusOK
}

func (u *UserData) UpdateSettings(settings *pg_models.UserSettings) int {
	if u == nil {
		log.Printf("[UserData.UpdateSettings] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if settings == nil || settings.UserID == uuid.Nil {
		log.Printf("[UserData.UpdateSettings] error: bad request, invalid settings or nil UserID (settings=%+v)", settings)
		return http.StatusBadRequest
	}

	if u.Settings == nil {
		u.Settings = &pg_models.UserSettings{}
	}

	if u.Settings.UserID != uuid.Nil && u.Settings.UserID != settings.UserID {
		log.Printf("[UserData.UpdateSettings] error: not acceptable, UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.Settings.UserID, settings.UserID)
		return http.StatusNotAcceptable
	}

	u.Settings.UserID = settings.UserID

	if settings.CaptureImages != nil {
		u.Settings.CaptureImages = settings.CaptureImages
	}

	if settings.CaptureDocuments != nil {
		u.Settings.CaptureDocuments = settings.CaptureDocuments
	}

	if settings.CaptureAudio != nil {
		u.Settings.CaptureAudio = settings.CaptureAudio
	}

	if settings.CaptureVideo != nil {
		u.Settings.CaptureVideo = settings.CaptureVideo
	}

	if settings.TrackTransactions != nil {
		u.Settings.TrackTransactions = settings.TrackTransactions
	}

	if settings.MonitoringType != nil && (strings.TrimSpace(*settings.MonitoringType) != "" || !models_enums.MonitoringTypeCheck(*settings.MonitoringType)) {
		u.Settings.MonitoringType = settings.MonitoringType
	}

	if settings.ReplyWhenOnline != nil {
		u.Settings.ReplyWhenOnline = settings.ReplyWhenOnline
	}

	if settings.AutoReplyEnabled != nil {
		u.Settings.AutoReplyEnabled = settings.AutoReplyEnabled
	}

	if settings.IdlePersonaDescription != nil && strings.TrimSpace(*settings.IdlePersonaDescription) != "" {
		u.Settings.IdlePersonaDescription = settings.IdlePersonaDescription
	}

	if settings.IdlePersonaStyle != nil && strings.TrimSpace(*settings.IdlePersonaStyle) != "" {
		u.Settings.IdlePersonaStyle = settings.IdlePersonaStyle
	}

	if settings.IdlePersonaBoundaries != nil && strings.TrimSpace(*settings.IdlePersonaBoundaries) != "" {
		u.Settings.IdlePersonaBoundaries = settings.IdlePersonaBoundaries
	}

	if settings.ThreatSensitivity != nil && strings.TrimSpace(*settings.ThreatSensitivity) != "" {
		u.Settings.ThreatSensitivity = settings.ThreatSensitivity
	}

	if len(settings.DashboardPreferences) > 0 {
		u.Settings.DashboardPreferences = settings.DashboardPreferences
	}

	if settings.CreatedAt != nil {
		u.Settings.CreatedAt = settings.CreatedAt
	}

	if settings.UpdatedAt != nil {
		u.Settings.UpdatedAt = settings.UpdatedAt
	}

	return http.StatusOK
}

func (u *UserData) UpdateUserConstraintPrompt(prompt *pg_models.UserConstraintPrompt) int {
	if u == nil {
		log.Printf("[UserData.UpdateConstraintPrompt] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if prompt == nil || prompt.UserID == uuid.Nil {
		log.Printf("[UserData.UpdateConstraintPrompt] error: bad request, invalid prompt or nil UserID (prompt=%+v)", prompt)
		return http.StatusBadRequest
	}

	if u.ConstraintPrompt == nil {
		u.ConstraintPrompt = &pg_models.UserConstraintPrompt{}
	}

	if u.ConstraintPrompt.UserID != uuid.Nil && u.ConstraintPrompt.UserID != prompt.UserID {
		log.Printf("[UserData.UpdateConstraintPrompt] error: not acceptable, UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.ConstraintPrompt.UserID, prompt.UserID)
		return http.StatusNotAcceptable
	}

	u.ConstraintPrompt.UserID = prompt.UserID

	if prompt.ThreatLevelPrompt != nil && strings.TrimSpace(*prompt.ThreatLevelPrompt) != "" {
		u.ConstraintPrompt.ThreatLevelPrompt = prompt.ThreatLevelPrompt
	}

	if prompt.ChatTypePrompt != nil && strings.TrimSpace(*prompt.ChatTypePrompt) != "" {
		u.ConstraintPrompt.ChatTypePrompt = prompt.ChatTypePrompt
	}

	if prompt.TransactionPrompt != nil && strings.TrimSpace(*prompt.TransactionPrompt) != "" {
		u.ConstraintPrompt.TransactionPrompt = prompt.TransactionPrompt
	}

	if prompt.UpdatedAt != nil {
		u.ConstraintPrompt.UpdatedAt = prompt.UpdatedAt
	}

	return http.StatusOK
}

func (u *UserData) PutChatEntities(c *pg_models.ChatEntities) int {
	if u == nil {
		log.Printf("[UserData.PutChatEntities] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if c == nil || c.ID == uuid.Nil || c.UserID == uuid.Nil {
		log.Printf("[UserData.PutChatEntities] error: bad request, nil entity or missing ID/UserID (entity=%+v)", c)
		return http.StatusBadRequest
	}

	if c.Kind != nil && models_enums.ChatKindCheck(*c.Kind) {
		log.Printf("[UserData.PutChatEntities] error: bad request, invalid Kind check (id=%s, user_id=%s, kind=%s)", c.ID, c.UserID, *c.Kind)
		return http.StatusBadRequest
	}

	if c.Relation != nil && models_enums.RelationLabelCheck(*c.Relation) {
		log.Printf("[UserData.PutChatEntities] error: bad request, invalid Relation check (id=%s, user_id=%s, relation=%s)", c.ID, c.UserID, *c.Relation)
		return http.StatusBadRequest
	}

	if c.ClassifiedBy != nil && models_enums.SenderTypeCheck(*c.ClassifiedBy) {
		log.Printf("[UserData.PutChatEntities] error: bad request, invalid ClassifiedBy check (id=%s, user_id=%s, classified_by=%s)", c.ID, c.UserID, *c.ClassifiedBy)
		return http.StatusBadRequest
	}

	id := c.ID.String()
	userid := c.UserID.String()

	if strings.TrimSpace(id) == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.PutChatEntities] error: bad request, empty string ID or UserID (id=%q, user_id=%q)", id, userid)
		return http.StatusBadRequest
	}

	if u.ChatEntities == nil {
		u.ChatEntities = make(map[string]*pg_models.ChatEntities)
	}

	if _, ok := u.ChatEntities[id]; ok {
		log.Printf("[UserData.PutChatEntities] error: conflict, chat entity already exists (id=%s, user_id=%s)", id, userid)
		return http.StatusConflict
	}

	u.ChatEntities[id] = c

	return http.StatusOK
}

func (u *UserData) UpdateChatEntities(c *pg_models.ChatEntities) int {
	if u == nil {
		log.Printf("[UserData.UpdateChatEntities] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if c == nil || c.ID == uuid.Nil || c.UserID == uuid.Nil {
		log.Printf("[UserData.UpdateChatEntities] error: bad request, nil entity or missing ID/UserID (entity=%+v)", c)
		return http.StatusBadRequest
	}

	id := c.ID.String()
	userid := c.UserID.String()

	if strings.TrimSpace(id) == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.UpdateChatEntities] error: bad request, empty string ID or UserID (id=%q, user_id=%q)", id, userid)
		return http.StatusBadRequest
	}

	if u.ChatEntities == nil {
		log.Printf("[UserData.UpdateChatEntities] error: not found, ChatEntities map is nil (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	existing, ok := u.ChatEntities[id]
	if !ok {
		log.Printf("[UserData.UpdateChatEntities] error: not found, chat entity does not exist (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	if existing == nil {
		log.Printf("[UserData.UpdateChatEntities] error: not found, existing chat entity entry is nil (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	if existing.UserID != c.UserID {
		log.Printf("[UserData.UpdateChatEntities] error: forbidden, owner mismatch (id=%s, existing_user_id=%s, incoming_user_id=%s)", id, existing.UserID, c.UserID)
		return http.StatusForbidden
	}

	assign := pg_models.ChatEntities{
		ID:     existing.ID,
		UserID: existing.UserID,
	}

	if c.WaJid != nil && strings.TrimSpace(*c.WaJid) != "" {
		val := strings.TrimSpace(*c.WaJid)
		assign.WaJid = &val
	} else {
		assign.WaJid = existing.WaJid
	}

	if c.Kind != nil && strings.TrimSpace(*c.Kind) != "" && models_enums.ChatKindCheck(*c.Kind) {
		val := strings.TrimSpace(*c.Kind)
		assign.Kind = &val
	} else {
		assign.Kind = existing.Kind
	}

	if c.DisplayName != nil && strings.TrimSpace(*c.DisplayName) != "" {
		val := strings.TrimSpace(*c.DisplayName)
		assign.DisplayName = &val
	} else {
		assign.DisplayName = existing.DisplayName
	}

	if c.Relation != nil && strings.TrimSpace(*c.Relation) != "" && models_enums.RelationLabelCheck(*c.Relation) {
		val := strings.TrimSpace(*c.Relation)
		assign.Relation = &val
	} else {
		assign.Relation = existing.Relation
	}

	if c.ClassifiedAt != nil {
		assign.ClassifiedAt = c.ClassifiedAt
	} else {
		assign.ClassifiedAt = existing.ClassifiedAt
	}

	if c.ClassifiedBy != nil && strings.TrimSpace(*c.ClassifiedBy) != "" && models_enums.SenderTypeCheck(*c.ClassifiedBy) {
		val := strings.TrimSpace(*c.ClassifiedBy)
		assign.ClassifiedBy = &val
	} else {
		assign.ClassifiedBy = existing.ClassifiedBy
	}

	if c.Nomor != nil && strings.TrimSpace(*c.Nomor) != "" {
		val := strings.TrimSpace(*c.Nomor)
		assign.Nomor = &val
	} else {
		assign.Nomor = existing.Nomor
	}

	if c.Awasi != nil {
		assign.Awasi = c.Awasi
	} else {
		assign.Awasi = existing.Awasi
	}

	if c.CreatedAt != nil {
		assign.CreatedAt = c.CreatedAt
	} else {
		assign.CreatedAt = existing.CreatedAt
	}

	if c.UpdatedAt != nil {
		assign.UpdatedAt = c.UpdatedAt
	} else {
		assign.UpdatedAt = existing.UpdatedAt
	}

	u.ChatEntities[id] = &assign

	return http.StatusOK
}

func (u *UserData) DeleteChatEntities(c *pg_models.ChatEntities) int {
	if u == nil {
		log.Printf("[UserData.DeleteChatEntities] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if c == nil || c.ID == uuid.Nil || c.UserID == uuid.Nil {
		log.Printf("[UserData.DeleteChatEntities] error: bad request, nil entity or missing ID/UserID (entity=%+v)", c)
		return http.StatusBadRequest
	}

	id := c.ID.String()
	userid := c.UserID.String()

	if strings.TrimSpace(id) == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.DeleteChatEntities] error: bad request, empty string ID or UserID (id=%q, user_id=%q)", id, userid)
		return http.StatusBadRequest
	}

	if u.ChatEntities == nil {
		log.Printf("[UserData.DeleteChatEntities] error: not found, ChatEntities map is nil (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	if _, ok := u.ChatEntities[id]; !ok {
		log.Printf("[UserData.DeleteChatEntities] error: not found, chat entity does not exist (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	delete(u.ChatEntities, id)

	return http.StatusOK
}

func (u *UserData) PutScheduledChat(s *pg_models.ScheduledChat) int {
	if u == nil {
		log.Printf("[UserData.PutScheduledChat] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if s == nil || s.ID == uuid.Nil || s.UserID == uuid.Nil {
		log.Printf("[UserData.PutScheduledChat] error: bad request, nil scheduled chat or missing ID/UserID (scheduled_chat=%+v)", s)
		return http.StatusBadRequest
	}

	id := s.ID.String()
	userid := s.UserID.String()

	if strings.TrimSpace(id) == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.PutScheduledChat] error: bad request, empty string ID or UserID (id=%q, user_id=%q)", id, userid)
		return http.StatusBadRequest
	}

	if u.ScheduledChats == nil {
		u.ScheduledChats = make(map[string]*pg_models.ScheduledChat)
	}

	if _, ok := u.ScheduledChats[id]; ok {
		log.Printf("[UserData.PutScheduledChat] error: conflict, scheduled chat already exists (id=%s, user_id=%s)", id, userid)
		return http.StatusConflict
	}

	if s.TargetKind != nil && strings.TrimSpace(*s.TargetKind) != "" {
		if !models_enums.ChatKindCheck(strings.TrimSpace(*s.TargetKind)) {
			log.Printf("[UserData.PutScheduledChat] error: bad request, invalid TargetKind (id=%s, user_id=%s, target_kind=%q)", id, userid, *s.TargetKind)
			return http.StatusBadRequest
		}
	}

	if s.Relation != nil && strings.TrimSpace(*s.Relation) != "" {
		if !models_enums.RelationLabelCheck(strings.TrimSpace(*s.Relation)) {
			log.Printf("[UserData.PutScheduledChat] error: bad request, invalid Relation (id=%s, user_id=%s, relation=%q)", id, userid, *s.Relation)
			return http.StatusBadRequest
		}
	}

	if s.Hari != nil {
		for _, h := range *s.Hari {
			trimmed := strings.TrimSpace(h)
			if trimmed == "" {
				continue
			}
			if !models_enums.HariCheck(trimmed) {
				log.Printf("[UserData.PutScheduledChat] error: bad request, invalid Hari value (id=%s, user_id=%s, hari=%q)", id, userid, h)
				return http.StatusBadRequest
			}
		}
	}

	u.ScheduledChats[id] = s

	return http.StatusOK
}

func (u *UserData) UpdateScheduledChat(s *pg_models.ScheduledChat) int {
	if u == nil {
		log.Printf("[UserData.UpdateScheduledChat] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if s == nil || s.ID == uuid.Nil || s.UserID == uuid.Nil {
		log.Printf("[UserData.UpdateScheduledChat] error: bad request, nil scheduled chat or missing ID/UserID (scheduled_chat=%+v)", s)
		return http.StatusBadRequest
	}

	id := s.ID.String()
	userid := s.UserID.String()

	if strings.TrimSpace(id) == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.UpdateScheduledChat] error: bad request, empty string ID or UserID (id=%q, user_id=%q)", id, userid)
		return http.StatusBadRequest
	}

	if u.ScheduledChats == nil {
		log.Printf("[UserData.UpdateScheduledChat] error: not found, ScheduledChats map is nil (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	existing, ok := u.ScheduledChats[id]
	if !ok {
		log.Printf("[UserData.UpdateScheduledChat] error: not found, scheduled chat does not exist (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	if existing == nil {
		log.Printf("[UserData.UpdateScheduledChat] error: not found, existing scheduled chat entry is nil (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	if existing.UserID != s.UserID {
		log.Printf("[UserData.UpdateScheduledChat] error: forbidden, owner mismatch (id=%s, existing_user_id=%s, incoming_user_id=%s)", id, existing.UserID, s.UserID)
		return http.StatusForbidden
	}

	assign := pg_models.ScheduledChat{
		ID:     existing.ID,
		UserID: existing.UserID,
	}

	if s.TargetJID != nil && strings.TrimSpace(*s.TargetJID) != "" {
		val := strings.TrimSpace(*s.TargetJID)
		assign.TargetJID = &val
	} else {
		assign.TargetJID = existing.TargetJID
	}

	if s.TargetKind != nil && strings.TrimSpace(*s.TargetKind) != "" {
		val := strings.TrimSpace(*s.TargetKind)
		if !models_enums.ChatKindCheck(val) {
			log.Printf("[UserData.UpdateScheduledChat] error: bad request, invalid TargetKind (id=%s, user_id=%s, target_kind=%q)", id, userid, *s.TargetKind)
			return http.StatusBadRequest
		}
		assign.TargetKind = &val
	} else {
		assign.TargetKind = existing.TargetKind
	}

	if s.MessageText != nil && strings.TrimSpace(*s.MessageText) != "" {
		val := strings.TrimSpace(*s.MessageText)
		assign.MessageText = &val
	} else {
		assign.MessageText = existing.MessageText
	}

	if s.ScheduledAt != nil {
		assign.ScheduledAt = s.ScheduledAt
	} else {
		assign.ScheduledAt = existing.ScheduledAt
	}

	if s.Hari != nil {
		validHari := make([]string, 0, len(*s.Hari))
		for _, h := range *s.Hari {
			trimmed := strings.TrimSpace(h)
			if trimmed == "" {
				continue
			}
			if !models_enums.HariCheck(trimmed) {
				log.Printf("[UserData.UpdateScheduledChat] error: bad request, invalid Hari value (id=%s, user_id=%s, hari=%q)", id, userid, h)
				return http.StatusBadRequest
			}
			validHari = append(validHari, trimmed)
		}
		if len(validHari) > 0 {
			assign.Hari = &validHari
		} else {
			assign.Hari = existing.Hari
		}
	} else {
		assign.Hari = existing.Hari
	}

	if s.LastTakedAt != nil {
		assign.LastTakedAt = s.LastTakedAt
	} else {
		assign.LastTakedAt = existing.LastTakedAt
	}

	if s.Nomor != nil {
		assign.Nomor = s.Nomor
	} else {
		assign.Nomor = existing.Nomor
	}

	if s.DisplayName != nil && strings.TrimSpace(*s.DisplayName) != "" {
		val := strings.TrimSpace(*s.DisplayName)
		assign.DisplayName = &val
	} else {
		assign.DisplayName = existing.DisplayName
	}

	if s.Relation != nil && strings.TrimSpace(*s.Relation) != "" {
		val := strings.TrimSpace(*s.Relation)
		if !models_enums.RelationLabelCheck(val) {
			log.Printf("[UserData.UpdateScheduledChat] error: bad request, invalid Relation (id=%s, user_id=%s, relation=%q)", id, userid, *s.Relation)
			return http.StatusBadRequest
		}
		assign.Relation = &val
	} else {
		assign.Relation = existing.Relation
	}

	if s.CreatedAt != nil {
		assign.CreatedAt = s.CreatedAt
	} else {
		assign.CreatedAt = existing.CreatedAt
	}

	if s.UpdatedAt != nil {
		assign.UpdatedAt = s.UpdatedAt
	} else {
		assign.UpdatedAt = existing.UpdatedAt
	}

	u.ScheduledChats[id] = &assign

	return http.StatusOK
}

func (u *UserData) DeleteScheduledChat(s *pg_models.ScheduledChat) int {
	if u == nil {
		log.Printf("[UserData.DeleteScheduledChat] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if s == nil || s.ID == uuid.Nil || s.UserID == uuid.Nil {
		log.Printf("[UserData.DeleteScheduledChat] error: bad request, nil scheduled chat or missing ID/UserID (scheduled_chat=%+v)", s)
		return http.StatusBadRequest
	}

	id := s.ID.String()
	userid := s.UserID.String()

	if strings.TrimSpace(id) == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.DeleteScheduledChat] error: bad request, empty string ID or UserID (id=%q, user_id=%q)", id, userid)
		return http.StatusBadRequest
	}

	if u.ScheduledChats == nil {
		log.Printf("[UserData.DeleteScheduledChat] error: not found, ScheduledChats map is nil (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	existing, ok := u.ScheduledChats[id]
	if !ok {
		log.Printf("[UserData.DeleteScheduledChat] error: not found, scheduled chat does not exist (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	if existing == nil {
		log.Printf("[UserData.DeleteScheduledChat] error: not found, existing scheduled chat entry is nil (id=%s, user_id=%s)", id, userid)
		return http.StatusNotFound
	}

	if existing.UserID != s.UserID {
		log.Printf("[UserData.DeleteScheduledChat] error: forbidden, owner mismatch (id=%s, existing_user_id=%s, incoming_user_id=%s)", id, existing.UserID, s.UserID)
		return http.StatusForbidden
	}

	delete(u.ScheduledChats, id)

	return http.StatusOK
}

func (u *UserData) UpdateAICredential(a *pg_models.UserAICredential[[]byte]) int {
	if u == nil {
		log.Printf("[UserData.UpdateAICredential] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if a == nil || a.UserID == uuid.Nil {
		log.Printf("[UserData.UpdateAICredential] error: bad request, nil credential or missing UserID (credential=%+v)", a)
		return http.StatusBadRequest
	}

	if strings.TrimSpace(a.UserID.String()) == "" {
		log.Printf("[UserData.UpdateAICredential] error: bad request, empty UserID string (user_id=%q)", a.UserID.String())
		return http.StatusBadRequest
	}

	if u.AICredential == nil || u.AICredential.UserID == uuid.Nil {
		var existingUserID uuid.UUID
		if u.AICredential != nil {
			existingUserID = u.AICredential.UserID
		}
		log.Printf("[UserData.UpdateAICredential] error: not found, existing AICredential missing or nil UserID (existing_user_id=%s, incoming_user_id=%s)", existingUserID, a.UserID)
		return http.StatusNotFound
	}

	if u.AICredential.UserID != a.UserID {
		log.Printf("[UserData.UpdateAICredential] error: forbidden, UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.AICredential.UserID, a.UserID)
		return http.StatusForbidden
	}

	existing := u.AICredential
	assign := pg_models.UserAICredential[string]{
		UserID: existing.UserID,
	}

	if a.GeminiAPIKeyEnc != nil && len(*a.GeminiAPIKeyEnc) > 0 {
		val := helper.DecodePayloadBytesToString(*a.GeminiAPIKeyEnc)
		assign.GeminiAPIKeyEnc = &val
	} else {
		assign.GeminiAPIKeyEnc = existing.GeminiAPIKeyEnc
	}

	if a.Tier != nil && strings.TrimSpace(*a.Tier) != "" {
		val := strings.TrimSpace(*a.Tier)
		if !models_enums.TierKeyCheck(val) {
			log.Printf("[UserData.UpdateAICredential] error: bad request, invalid Tier (user_id=%s, tier=%q)", a.UserID, *a.Tier)
			return http.StatusBadRequest
		}
		assign.Tier = &val
	} else {
		assign.Tier = existing.Tier
	}

	if a.UpdatedAt != nil {
		assign.UpdatedAt = a.UpdatedAt
	} else {
		assign.UpdatedAt = existing.UpdatedAt
	}

	u.AICredential = &assign

	return http.StatusOK
}

func (u *UserData) PutPrivacyExclusion(excl *pg_models.PrivacyRelationExclusion) int {
	if u == nil {
		log.Printf("[UserData.PutPrivacyExclusion] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if excl == nil || excl.ID == nil || *excl.ID == 0 {
		log.Printf("[UserData.PutPrivacyExclusion] error: bad request, nil exclusion or missing/zero ID (exclusion=%+v)", excl)
		return http.StatusBadRequest
	}

	if u.Users != nil && u.Users.ID != uuid.Nil && excl.UserID != uuid.Nil && u.Users.ID != excl.UserID {
		log.Printf("[UserData.PutPrivacyExclusion] error: not acceptable, UserID mismatch (exclusion_id=%d, existing_user_id=%s, incoming_user_id=%s)", *excl.ID, u.Users.ID, excl.UserID)
		return http.StatusNotAcceptable
	}

	if u.PrivacyExclusions == nil {
		u.PrivacyExclusions = make(map[int64]*pg_models.PrivacyRelationExclusion)
	}

	id := *excl.ID
	if _, exists := u.PrivacyExclusions[id]; !exists {
		log.Printf("[UserData.PutPrivacyExclusion] error: not found, privacy exclusion does not exist (exclusion_id=%d, user_id=%s)", id, excl.UserID)
		return http.StatusNotFound
	}

	u.PrivacyExclusions[id] = excl
	return http.StatusOK
}

func (u *UserData) PatchPrivacyExclusion(excl *pg_models.PrivacyRelationExclusion) int {
	if u == nil {
		log.Printf("[UserData.PatchPrivacyExclusion] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if excl == nil || excl.ID == nil || *excl.ID == 0 {
		log.Printf("[UserData.PatchPrivacyExclusion] error: bad request, nil exclusion or missing/zero ID (exclusion=%+v)", excl)
		return http.StatusBadRequest
	}

	if u.PrivacyExclusions == nil {
		log.Printf("[UserData.PatchPrivacyExclusion] error: not found, PrivacyExclusions map is nil (exclusion_id=%d)", *excl.ID)
		return http.StatusNotFound
	}

	id := *excl.ID
	existing, exists := u.PrivacyExclusions[id]
	if !exists {
		log.Printf("[UserData.PatchPrivacyExclusion] error: not found, privacy exclusion does not exist (exclusion_id=%d)", id)
		return http.StatusNotFound
	}

	if existing == nil {
		existing = &pg_models.PrivacyRelationExclusion{ID: excl.ID}
	}

	if excl.UserID != uuid.Nil {
		if u.Users != nil && u.Users.ID != uuid.Nil && u.Users.ID != excl.UserID {
			log.Printf("[UserData.PatchPrivacyExclusion] error: not acceptable, UserID mismatch (exclusion_id=%d, existing_user_id=%s, incoming_user_id=%s)", id, u.Users.ID, excl.UserID)
			return http.StatusNotAcceptable
		}
		existing.UserID = excl.UserID
	}

	if excl.Relation != nil && strings.TrimSpace(*excl.Relation) != "" {
		existing.Relation = excl.Relation
	}

	if excl.CreatedAt != nil {
		existing.CreatedAt = excl.CreatedAt
	}

	u.PrivacyExclusions[id] = existing
	return http.StatusOK
}

func (u *UserData) DeletePrivacyExclusion(id int64) int {
	if u == nil {
		log.Printf("[UserData.DeletePrivacyExclusion] error: UserData receiver is nil (exclusion_id=%d)", id)
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if id == 0 {
		log.Printf("[UserData.DeletePrivacyExclusion] error: bad request, exclusion ID is zero")
		return http.StatusBadRequest
	}

	if u.PrivacyExclusions == nil {
		log.Printf("[UserData.DeletePrivacyExclusion] error: not found, PrivacyExclusions map is nil (exclusion_id=%d)", id)
		return http.StatusNotFound
	}

	if _, exists := u.PrivacyExclusions[id]; !exists {
		log.Printf("[UserData.DeletePrivacyExclusion] error: not found, privacy exclusion does not exist (exclusion_id=%d)", id)
		return http.StatusNotFound
	}

	delete(u.PrivacyExclusions, id)
	return http.StatusOK
}
