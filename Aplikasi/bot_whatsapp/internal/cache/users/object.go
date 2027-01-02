package users_cache

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type UserData struct {
	Mutex              sync.RWMutex
	Users              *pg_models.Users
	PhoneNumberChanged chan string
	Settings           *pg_models.UserSettings
	ConstraintPrompt   *pg_models.UserConstraintPrompt
	ChatEntities       map[string]*pg_models.ChatEntities
	ScheduledChats     map[string]*pg_models.ScheduledChat
	NewScheduledChats  chan string
	AICredential       *pg_models.UserAICredential[string]
	ModelPreference    *pg_models.UserModelPreference
	PrivacyExclusions  map[string]*pg_models.PrivacyRelationExclusion
	Delete             chan<- string
	Websocket          *websocket.Conn
	SendMessage        chan *pg_models.ScheduledChat
	CancelBotActive    context.CancelFunc
}

func NewUserData(
	ctx context.Context,
	userID uuid.UUID,
	deleteCh chan<- string,
	conn *websocket.Conn,
) (*UserData, int) {
	const service = "NewUserData"

	if userID == uuid.Nil {
		log.Printf("[%s] error: invalid userID (nil UUID)", service)
		return nil, http.StatusBadRequest
	}
	if ctx == nil {
		log.Printf("[%s] warn: ctx is nil, falling back to context.Background() (user_id=%s)", service, userID)
		ctx = context.Background()
	}

	log.Printf("[%s] starting load (user_id=%s, has_ws=%v, has_delete_ch=%v)", service, userID, conn != nil, deleteCh != nil)

	isOK := func(s int) bool {
		return s >= http.StatusOK && s < http.StatusMultipleChoices
	}

	// Single object (wajib ketemu, ambil indeks 0)
	usersList, status := (&pg_models.Users{ID: userID}).Get(ctx)
	if !isOK(status) {
		log.Printf("[%s] error: failed to fetch Users (user_id=%s, status=%d)", service, userID, status)
		return nil, status
	}
	if len(usersList) == 0 {
		log.Printf("[%s] error: Users not found (user_id=%s, status=%d)", service, userID, status)
		return nil, http.StatusNotFound
	}
	log.Printf("[%s] loaded Users (user_id=%s, status=%d, count=%d)", service, userID, status, len(usersList))

	settingsList, status := (&pg_models.UserSettings{UserID: userID}).Get(ctx)
	if !isOK(status) {
		log.Printf("[%s] error: failed to fetch UserSettings (user_id=%s, status=%d)", service, userID, status)
		return nil, status
	}
	if len(settingsList) == 0 {
		log.Printf("[%s] error: UserSettings not found (user_id=%s, status=%d)", service, userID, status)
		return nil, http.StatusNotFound
	}
	log.Printf("[%s] loaded UserSettings (user_id=%s, status=%d, count=%d)", service, userID, status, len(settingsList))

	constraintList, status := (&pg_models.UserConstraintPrompt{UserID: userID}).Get(ctx)
	if !isOK(status) {
		log.Printf("[%s] error: failed to fetch UserConstraintPrompt (user_id=%s, status=%d)", service, userID, status)
		return nil, status
	}
	if len(constraintList) == 0 {
		log.Printf("[%s] error: UserConstraintPrompt not found (user_id=%s, status=%d)", service, userID, status)
		return nil, http.StatusNotFound
	}
	log.Printf("[%s] loaded UserConstraintPrompt (user_id=%s, status=%d, count=%d)", service, userID, status, len(constraintList))

	fromCoreApiAiCred, status := (&pg_models.UserAICredential[[]byte]{UserID: userID}).Get(ctx)
	if !isOK(status) {
		log.Printf("[%s] error: failed to fetch UserAICredential (user_id=%s, status=%d)", service, userID, status)
		return nil, status
	}
	if len(fromCoreApiAiCred) == 0 {
		log.Printf("[%s] error: UserAICredential not found (user_id=%s, status=%d)", service, userID, status)
		return nil, http.StatusNotFound
	}

	hasRawKey := fromCoreApiAiCred[0].GeminiAPIKeyEnc != nil
	rawKeyLen := 0
	if hasRawKey {
		rawKeyLen = len(*fromCoreApiAiCred[0].GeminiAPIKeyEnc)
	}
	log.Printf("[%s] loaded UserAICredential (user_id=%s, status=%d, count=%d, raw_key_present=%v, raw_key_len=%d)", service, userID, status, len(fromCoreApiAiCred), hasRawKey, rawKeyLen)

	key := string(*fromCoreApiAiCred[0].GeminiAPIKeyEnc)

	log.Printf("[DEBUG] raw_str key=%q", key)

	var aiCredList *pg_models.UserAICredential[string] = &pg_models.UserAICredential[string]{
		UserID:          fromCoreApiAiCred[0].UserID,
		GeminiAPIKeyEnc: &key,
		Tier:            fromCoreApiAiCred[0].Tier,
		UpdatedAt:       fromCoreApiAiCred[0].UpdatedAt,
	}

	modelPrefList, status := (&pg_models.UserModelPreference{UserID: userID}).Get(ctx)
	if !isOK(status) {
		log.Printf("[%s] error: failed to fetch UserModelPreference (user_id=%s, status=%d)", service, userID, status)
		return nil, status
	}
	if len(modelPrefList) == 0 {
		log.Printf("[%s] error: UserModelPreference not found (user_id=%s, status=%d)", service, userID, status)
		return nil, http.StatusNotFound
	}
	log.Printf("[%s] loaded UserModelPreference (user_id=%s, status=%d, count=%d)", service, userID, status, len(modelPrefList))

	// Map (dapat tidak dapat tidak masalah)
	chatEntities := make(map[string]*pg_models.ChatEntities)
	if list, s := (&pg_models.ChatEntities{UserID: userID}).Get(ctx); isOK(s) {
		skipped := 0
		for i := range list {
			if list[i].WaJid != nil {
				if key := strings.TrimSpace(*list[i].WaJid); key != "" {
					list[i].WaJid = &key
					chatEntities[key] = &list[i]
					continue
				}
			}
			skipped++
		}
		log.Printf("[%s] loaded ChatEntities (user_id=%s, status=%d, fetched=%d, mapped=%d, skipped=%d)", service, userID, s, len(list), len(chatEntities), skipped)
	} else {
		log.Printf("[%s] warn: failed to fetch ChatEntities, continuing with empty map (user_id=%s, status=%d)", service, userID, s)
	}

	scheduledChats := make(map[string]*pg_models.ScheduledChat)
	if list, s := (&pg_models.ScheduledChat{UserID: userID}).Get(ctx); isOK(s) {
		skipped := 0
		for i := range list {
			if list[i].ID != uuid.Nil {
				scheduledChats[list[i].ID.String()] = &list[i]
			} else {
				skipped++
			}
		}
		log.Printf("[%s] loaded ScheduledChats (user_id=%s, status=%d, fetched=%d, mapped=%d, skipped=%d)", service, userID, s, len(list), len(scheduledChats), skipped)
	} else {
		log.Printf("[%s] warn: failed to fetch ScheduledChats, continuing with empty map (user_id=%s, status=%d)", service, userID, s)
	}

	privacyExclusions := make(map[string]*pg_models.PrivacyRelationExclusion)
	if list, s := (&pg_models.PrivacyRelationExclusion{UserID: userID}).Get(ctx); isOK(s) {
		skipped := 0
		for i := range list {
			if list[i].Relation != nil {
				if key := strings.TrimSpace(*list[i].Relation); key != "" {
					list[i].Relation = &key
					privacyExclusions[key] = &list[i]
					continue
				}
			}
			skipped++
		}
		log.Printf("[%s] loaded PrivacyRelationExclusion (user_id=%s, status=%d, fetched=%d, mapped=%d, skipped=%d)", service, userID, s, len(list), len(privacyExclusions), skipped)
	} else {
		log.Printf("[%s] warn: failed to fetch PrivacyRelationExclusion, continuing with empty map (user_id=%s, status=%d)", service, userID, s)
	}

	log.Printf(
		"[%s] completed (user_id=%s, chat_entities=%d, scheduled_chats=%d, privacy_exclusions=%d)",
		service,
		userID,
		len(chatEntities),
		len(scheduledChats),
		len(privacyExclusions),
	)

	// Println()
	fmt.Println("WWW, NewUserData Berhasil")

	return &UserData{
		Mutex:              sync.RWMutex{},
		Users:              &usersList[0],
		Settings:           &settingsList[0],
		ConstraintPrompt:   &constraintList[0],
		ChatEntities:       chatEntities,
		ScheduledChats:     scheduledChats,
		AICredential:       aiCredList,
		ModelPreference:    &modelPrefList[0],
		PrivacyExclusions:  privacyExclusions,
		Websocket:          conn,
		Delete:             deleteCh,
		PhoneNumberChanged: make(chan string, 20),
		NewScheduledChats:  make(chan string, 20),
		SendMessage:        make(chan *pg_models.ScheduledChat, 20),
	}, http.StatusOK
}

func (u *UserData) GetUsers() pg_models.Users {
	u.Mutex.Lock()
	cpy := *u.Users
	u.Mutex.Unlock()
	return cpy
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
		log.Printf("[UserData.UpdateUsers] error: user mismatch or no active bot (existing_user_id=%s, incoming_user_id=%s)", existingID, user.ID)
		return http.StatusNotFound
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

	if user.PhoneNumber != u.Users.PhoneNumber {
		u.PhoneNumberChanged <- *user.PhoneNumber
	}

	return http.StatusOK
}

func (u *UserData) DeleteUsers(id uuid.UUID) int {
	if u == nil {
		log.Printf("[UserData.DeleteUsers] error: UserData receiver is nil (target_id=%s)", id)
		return http.StatusBadRequest
	}
	if id == uuid.Nil {
		log.Printf("[UserData.DeleteUsers] error: bad request, target user ID is nil")
		return http.StatusBadRequest
	}

	u.Mutex.Lock()
	if u.Users == nil || u.Users.ID != id {
		var existingID uuid.UUID
		if u.Users != nil {
			existingID = u.Users.ID
		}
		u.Mutex.Unlock()
		log.Printf("[UserData.DeleteUsers] error: user mismatch or missing (existing_id=%s, target_id=%s)", existingID, id)
		return http.StatusNotFound
	}

	userIDStr := u.Users.ID.String()
	delCh := u.Delete
	ws := u.Websocket
	cancel := u.CancelBotActive

	// Kosongkan isi map sebelum referensinya diputus (aman walau map nil).
	clear(u.ChatEntities)
	clear(u.ScheduledChats)
	clear(u.PrivacyExclusions)

	// Kosongkan sisa buffer channel (tanpa close agar pengirim konkuren tidak panic).
	for i := len(u.PhoneNumberChanged); i > 0; i-- {
		select {
		case <-u.PhoneNumberChanged:
		default:
		}
	}
	for i := len(u.NewScheduledChats); i > 0; i-- {
		select {
		case <-u.NewScheduledChats:
		default:
		}
	}
	for i := len(u.SendMessage); i > 0; i-- {
		select {
		case <-u.SendMessage:
		default:
		}
	}

	// Null-kan seluruh field selain u.Mutex agar referensi dilepas dan bisa di-GC.
	u.Users = nil
	u.PhoneNumberChanged = nil
	u.Settings = nil
	u.ConstraintPrompt = nil
	u.ChatEntities = nil
	u.ScheduledChats = nil
	u.NewScheduledChats = nil
	u.AICredential = nil
	u.ModelPreference = nil
	u.PrivacyExclusions = nil
	u.Delete = nil
	u.Websocket = nil
	u.SendMessage = nil
	u.CancelBotActive = nil

	u.Mutex.Unlock()

	// Cancel bot & tutup websocket di luar lock agar tidak deadlock.
	if cancel != nil {
		cancel()
	}
	if ws != nil {
		if err := ws.Close(); err != nil {
			log.Printf("[UserData.DeleteUsers] warn: failed to close websocket connection (user_id=%s, err=%v)", userIDStr, err)
		}
	}

	if delCh == nil {
		log.Printf("[UserData.DeleteUsers] error: Delete channel is nil / bot not responding (user_id=%s)", userIDStr)
		return http.StatusGatewayTimeout
	}

	delCh <- userIDStr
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
		log.Printf("[UserData.UpdateSettings] error: UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.Settings.UserID, settings.UserID)
		return http.StatusUnprocessableEntity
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
		log.Printf("[UserData.UpdateConstraintPrompt] error: UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.ConstraintPrompt.UserID, prompt.UserID)
		return http.StatusUnprocessableEntity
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

	if c == nil || c.ID == uuid.Nil || c.UserID == uuid.Nil || c.WaJid == nil {
		log.Printf("[UserData.PutChatEntities] error: bad request, nil entity or missing ID/UserID/WaJid (entity=%+v)", c)
		return http.StatusBadRequest
	}

	if c.Kind != nil && !models_enums.ChatKindCheck(*c.Kind) {
		log.Printf("[UserData.PutChatEntities] error: bad request, invalid Kind check (id=%s, user_id=%s, kind=%s)", c.ID, c.UserID, *c.Kind)
		return http.StatusBadRequest
	}

	if c.Relation != nil && !models_enums.RelationLabelCheck(*c.Relation) {
		log.Printf("[UserData.PutChatEntities] error: bad request, invalid Relation check (id=%s, user_id=%s, relation=%s)", c.ID, c.UserID, *c.Relation)
		return http.StatusBadRequest
	}

	if c.ClassifiedBy != nil && !models_enums.SenderTypeCheck(*c.ClassifiedBy) {
		log.Printf("[UserData.PutChatEntities] error: bad request, invalid ClassifiedBy check (id=%s, user_id=%s, classified_by=%s)", c.ID, c.UserID, *c.ClassifiedBy)
		return http.StatusBadRequest
	}

	waJid := strings.TrimSpace(*c.WaJid)
	userid := c.UserID.String()

	if waJid == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.PutChatEntities] error: bad request, empty WaJid or UserID (wa_jid=%q, user_id=%q)", waJid, userid)
		return http.StatusBadRequest
	}

	if u.ChatEntities == nil {
		u.ChatEntities = make(map[string]*pg_models.ChatEntities)
	}

	if _, ok := u.ChatEntities[waJid]; ok {
		log.Printf("[UserData.PutChatEntities] error: conflict, chat entity already exists (wa_jid=%s, user_id=%s)", waJid, userid)
		return http.StatusConflict
	}

	c.WaJid = &waJid
	u.ChatEntities[waJid] = c

	return http.StatusOK
}

func (u *UserData) UpdateChatEntities(c *pg_models.ChatEntities) int {
	if u == nil {
		log.Printf("[UserData.UpdateChatEntities] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if c == nil || c.ID == uuid.Nil || c.UserID == uuid.Nil || c.WaJid == nil {
		log.Printf("[UserData.UpdateChatEntities] error: bad request, nil entity or missing ID/UserID/WaJid (entity=%+v)", c)
		return http.StatusBadRequest
	}

	waJid := strings.TrimSpace(*c.WaJid)
	userid := c.UserID.String()

	if waJid == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.UpdateChatEntities] error: bad request, empty WaJid or UserID (wa_jid=%q, user_id=%q)", waJid, userid)
		return http.StatusBadRequest
	}

	if u.ChatEntities == nil {
		log.Printf("[UserData.UpdateChatEntities] error: not found, ChatEntities map is nil (wa_jid=%s, user_id=%s)", waJid, userid)
		return http.StatusNotFound
	}

	existing, ok := u.ChatEntities[waJid]
	if !ok {
		log.Printf("[UserData.UpdateChatEntities] error: not found, chat entity does not exist (wa_jid=%s, user_id=%s)", waJid, userid)
		return http.StatusNotFound
	}

	if existing == nil {
		log.Printf("[UserData.UpdateChatEntities] error: not found, existing chat entity entry is nil (wa_jid=%s, user_id=%s)", waJid, userid)
		return http.StatusNotFound
	}

	if existing.UserID != c.UserID {
		log.Printf("[UserData.UpdateChatEntities] error: unprocessable entity, owner mismatch (wa_jid=%s, existing_user_id=%s, incoming_user_id=%s)", waJid, existing.UserID, c.UserID)
		return http.StatusUnprocessableEntity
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

	u.ChatEntities[waJid] = &assign

	return http.StatusOK
}

func (u *UserData) DeleteChatEntities(c *pg_models.ChatEntities) int {
	if u == nil {
		log.Printf("[UserData.DeleteChatEntities] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if c == nil || c.ID == uuid.Nil || c.UserID == uuid.Nil || c.WaJid == nil {
		log.Printf("[UserData.DeleteChatEntities] error: bad request, nil entity or missing ID/UserID/WaJid (entity=%+v)", c)
		return http.StatusBadRequest
	}

	waJid := strings.TrimSpace(*c.WaJid)
	userid := c.UserID.String()

	if waJid == "" || strings.TrimSpace(userid) == "" {
		log.Printf("[UserData.DeleteChatEntities] error: bad request, empty WaJid or UserID (wa_jid=%q, user_id=%q)", waJid, userid)
		return http.StatusBadRequest
	}

	if u.ChatEntities == nil {
		log.Printf("[UserData.DeleteChatEntities] error: not found, ChatEntities map is nil (wa_jid=%s, user_id=%s)", waJid, userid)
		return http.StatusNotFound
	}

	if _, ok := u.ChatEntities[waJid]; !ok {
		log.Printf("[UserData.DeleteChatEntities] error: not found, chat entity does not exist (wa_jid=%s, user_id=%s)", waJid, userid)
		return http.StatusNotFound
	}

	delete(u.ChatEntities, waJid)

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
		log.Printf("[UserData.UpdateScheduledChat] error: unprocessable entity, owner mismatch (id=%s, existing_user_id=%s, incoming_user_id=%s)", id, existing.UserID, s.UserID)
		return http.StatusUnprocessableEntity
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
		log.Printf("[UserData.DeleteScheduledChat] error: unprocessable entity, owner mismatch (id=%s, existing_user_id=%s, incoming_user_id=%s)", id, existing.UserID, s.UserID)
		return http.StatusUnprocessableEntity
	}

	delete(u.ScheduledChats, id)

	return http.StatusOK
}

func (u *UserData) UpdateAICredential(a *pg_models.UserAICredential[string]) int {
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
		log.Printf("[UserData.UpdateAICredential] error: unprocessable entity, UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.AICredential.UserID, a.UserID)
		return http.StatusUnprocessableEntity
	}

	existing := u.AICredential
	assign := pg_models.UserAICredential[string]{
		UserID: existing.UserID,
	}

	if a.GeminiAPIKeyEnc != nil && strings.TrimSpace(*a.GeminiAPIKeyEnc) != "" {
		assign.GeminiAPIKeyEnc = a.GeminiAPIKeyEnc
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

	if excl.Relation == nil || strings.TrimSpace(*excl.Relation) == "" {
		log.Printf("[UserData.PutPrivacyExclusion] error: bad request, empty Relation (exclusion_id=%d, user_id=%s)", *excl.ID, excl.UserID)
		return http.StatusBadRequest
	}

	if u.Users != nil && u.Users.ID != uuid.Nil && excl.UserID != uuid.Nil && u.Users.ID != excl.UserID {
		log.Printf("[UserData.PutPrivacyExclusion] error: unprocessable entity, UserID mismatch (exclusion_id=%d, existing_user_id=%s, incoming_user_id=%s)", *excl.ID, u.Users.ID, excl.UserID)
		return http.StatusUnprocessableEntity
	}

	if u.PrivacyExclusions == nil {
		u.PrivacyExclusions = make(map[string]*pg_models.PrivacyRelationExclusion)
	}

	id := *excl.ID
	relation := strings.TrimSpace(*excl.Relation)
	if _, exists := u.PrivacyExclusions[relation]; exists {
		log.Printf("[UserData.PutPrivacyExclusion] error: conflict, privacy exclusion already exists (exclusion_id=%d, relation=%s, user_id=%s)", id, relation, excl.UserID)
		return http.StatusConflict
	}

	excl.Relation = &relation
	u.PrivacyExclusions[relation] = excl
	return http.StatusOK
}

func (u *UserData) UpdatePrivacyExclusion(excl *pg_models.PrivacyRelationExclusion) int {
	if u == nil {
		log.Printf("[UserData.UpdatePrivacyExclusion] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if excl == nil || excl.ID == nil || *excl.ID == 0 {
		log.Printf("[UserData.UpdatePrivacyExclusion] error: bad request, nil exclusion or missing/zero ID (exclusion=%+v)", excl)
		return http.StatusBadRequest
	}

	if u.PrivacyExclusions == nil {
		log.Printf("[UserData.UpdatePrivacyExclusion] error: not found, PrivacyExclusions map is nil (exclusion_id=%d)", *excl.ID)
		return http.StatusNotFound
	}

	id := *excl.ID
	existing, exists := u.PrivacyExclusions[*excl.Relation]
	if !exists {
		log.Printf("[UserData.UpdatePrivacyExclusion] error: not found, privacy exclusion does not exist (exclusion_id=%d)", id)
		return http.StatusNotFound
	}

	if existing == nil {
		existing = &pg_models.PrivacyRelationExclusion{ID: excl.ID}
	}

	if excl.UserID != uuid.Nil {
		if u.Users != nil && u.Users.ID != uuid.Nil && u.Users.ID != excl.UserID {
			log.Printf("[UserData.UpdatePrivacyExclusion] error: unprocessable entity, UserID mismatch (exclusion_id=%d, existing_user_id=%s, incoming_user_id=%s)", id, u.Users.ID, excl.UserID)
			return http.StatusUnprocessableEntity
		}
		existing.UserID = excl.UserID
	}

	if excl.Relation != nil && strings.TrimSpace(*excl.Relation) != "" {
		existing.Relation = excl.Relation
	}

	if excl.CreatedAt != nil {
		existing.CreatedAt = excl.CreatedAt
	}

	u.PrivacyExclusions[*excl.Relation] = existing
	return http.StatusOK
}

func (u *UserData) DeletePrivacyExclusion(relation string) int {
	if u == nil {
		log.Printf("[UserData.DeletePrivacyExclusion] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if strings.TrimSpace(relation) == "" {
		log.Printf("[UserData.DeletePrivacyExclusion] error: bad request, relation is empty")
		return http.StatusBadRequest
	}

	if u.PrivacyExclusions == nil {
		log.Printf("[UserData.DeletePrivacyExclusion] error: not found, PrivacyExclusions map is nil")
		return http.StatusNotFound
	}

	if _, exists := u.PrivacyExclusions[relation]; !exists {
		log.Printf("[UserData.DeletePrivacyExclusion] error: not found, privacy exclusion does not exist ")
		return http.StatusNotFound
	}

	delete(u.PrivacyExclusions, relation)
	return http.StatusOK
}

func (u *UserData) PutModelPreference(pref *pg_models.UserModelPreference) int {
	if u == nil {
		log.Printf("[UserData.PutModelPreference] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if pref == nil || pref.UserID == uuid.Nil {
		log.Printf("[UserData.PutModelPreference] error: bad request, nil preference or missing UserID (pref=%+v)", pref)
		return http.StatusBadRequest
	}

	if u.Users != nil && u.Users.ID != uuid.Nil && u.Users.ID != pref.UserID {
		log.Printf("[UserData.PutModelPreference] error: unprocessable entity, UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.Users.ID, pref.UserID)
		return http.StatusUnprocessableEntity
	}

	if u.ModelPreference != nil && u.ModelPreference.UserID != uuid.Nil && u.ModelPreference.UserID != pref.UserID {
		log.Printf("[UserData.PutModelPreference] error: unprocessable entity, preference UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.ModelPreference.UserID, pref.UserID)
		return http.StatusUnprocessableEntity
	}

	if pref.TextAnalyze != nil && strings.TrimSpace(*pref.TextAnalyze) != "" {
		val := strings.TrimSpace(*pref.TextAnalyze)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.PutModelPreference] error: bad request, invalid TextAnalyze model (user_id=%s, model=%q)", pref.UserID, *pref.TextAnalyze)
			return http.StatusBadRequest
		}
	}

	if pref.MediaAnalyze != nil && strings.TrimSpace(*pref.MediaAnalyze) != "" {
		val := strings.TrimSpace(*pref.MediaAnalyze)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.PutModelPreference] error: bad request, invalid MediaAnalyze model (user_id=%s, model=%q)", pref.UserID, *pref.MediaAnalyze)
			return http.StatusBadRequest
		}
	}

	if pref.SummarizeAnalyze != nil && strings.TrimSpace(*pref.SummarizeAnalyze) != "" {
		val := strings.TrimSpace(*pref.SummarizeAnalyze)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.PutModelPreference] error: bad request, invalid SummarizeAnalyze model (user_id=%s, model=%q)", pref.UserID, *pref.SummarizeAnalyze)
			return http.StatusBadRequest
		}
	}

	if pref.RespondChat != nil && strings.TrimSpace(*pref.RespondChat) != "" {
		val := strings.TrimSpace(*pref.RespondChat)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.PutModelPreference] error: bad request, invalid RespondChat model (user_id=%s, model=%q)", pref.UserID, *pref.RespondChat)
			return http.StatusBadRequest
		}
	}

	u.ModelPreference = pref
	return http.StatusOK
}

func (u *UserData) UpdateModelPreference(pref *pg_models.UserModelPreference) int {
	if u == nil {
		log.Printf("[UserData.UpdateModelPreference] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if pref == nil || pref.UserID == uuid.Nil {
		log.Printf("[UserData.UpdateModelPreference] error: bad request, nil preference or missing UserID (pref=%+v)", pref)
		return http.StatusBadRequest
	}

	if u.ModelPreference == nil {
		u.ModelPreference = &pg_models.UserModelPreference{}
	}

	if u.ModelPreference.UserID != uuid.Nil && u.ModelPreference.UserID != pref.UserID {
		log.Printf("[UserData.UpdateModelPreference] error: unprocessable entity, UserID mismatch (existing_user_id=%s, incoming_user_id=%s)", u.ModelPreference.UserID, pref.UserID)
		return http.StatusUnprocessableEntity
	}

	assign := pg_models.UserModelPreference{
		UserID: pref.UserID,
	}

	if pref.TextAnalyze != nil && strings.TrimSpace(*pref.TextAnalyze) != "" {
		val := strings.TrimSpace(*pref.TextAnalyze)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.UpdateModelPreference] error: bad request, invalid TextAnalyze model (user_id=%s, model=%q)", pref.UserID, *pref.TextAnalyze)
			return http.StatusBadRequest
		}
		assign.TextAnalyze = &val
	} else {
		assign.TextAnalyze = u.ModelPreference.TextAnalyze
	}

	if pref.MediaAnalyze != nil && strings.TrimSpace(*pref.MediaAnalyze) != "" {
		val := strings.TrimSpace(*pref.MediaAnalyze)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.UpdateModelPreference] error: bad request, invalid MediaAnalyze model (user_id=%s, model=%q)", pref.UserID, *pref.MediaAnalyze)
			return http.StatusBadRequest
		}
		assign.MediaAnalyze = &val
	} else {
		assign.MediaAnalyze = u.ModelPreference.MediaAnalyze
	}

	if pref.SummarizeAnalyze != nil && strings.TrimSpace(*pref.SummarizeAnalyze) != "" {
		val := strings.TrimSpace(*pref.SummarizeAnalyze)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.UpdateModelPreference] error: bad request, invalid SummarizeAnalyze model (user_id=%s, model=%q)", pref.UserID, *pref.SummarizeAnalyze)
			return http.StatusBadRequest
		}
		assign.SummarizeAnalyze = &val
	} else {
		assign.SummarizeAnalyze = u.ModelPreference.SummarizeAnalyze
	}

	if pref.RespondChat != nil && strings.TrimSpace(*pref.RespondChat) != "" {
		val := strings.TrimSpace(*pref.RespondChat)
		if !models_enums.ModelCheck(val) {
			log.Printf("[UserData.UpdateModelPreference] error: bad request, invalid RespondChat model (user_id=%s, model=%q)", pref.UserID, *pref.RespondChat)
			return http.StatusBadRequest
		}
		assign.RespondChat = &val
	} else {
		assign.RespondChat = u.ModelPreference.RespondChat
	}

	if pref.UpdatedAt != nil {
		assign.UpdatedAt = pref.UpdatedAt
	} else {
		assign.UpdatedAt = u.ModelPreference.UpdatedAt
	}

	u.ModelPreference = &assign
	return http.StatusOK
}

func (u *UserData) DeleteModelPreference(userID uuid.UUID) int {
	if u == nil {
		log.Printf("[UserData.DeleteModelPreference] error: UserData receiver is nil (user_id=%s)", userID)
		return http.StatusBadRequest
	}
	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if userID == uuid.Nil {
		log.Printf("[UserData.DeleteModelPreference] error: bad request, user ID is nil")
		return http.StatusBadRequest
	}

	if u.ModelPreference == nil {
		log.Printf("[UserData.DeleteModelPreference] error: not found, ModelPreference is nil (user_id=%s)", userID)
		return http.StatusNotFound
	}

	if u.ModelPreference.UserID != uuid.Nil && u.ModelPreference.UserID != userID {
		log.Printf("[UserData.DeleteModelPreference] error: unprocessable entity, UserID mismatch (existing_user_id=%s, target_user_id=%s)", u.ModelPreference.UserID, userID)
		return http.StatusUnprocessableEntity
	}

	u.ModelPreference = nil
	return http.StatusOK
}

func (u *UserData) AddCancelBotActive(cancel context.CancelFunc) {
	if u == nil {
		log.Printf("[UserData.AddCancelBotActive] error: UserData receiver is nil")
		return
	}

	u.Mutex.Lock()
	oldCancel := u.CancelBotActive
	u.CancelBotActive = cancel
	u.Mutex.Unlock()

	if oldCancel != nil {
		oldCancel()
	}
}

func (u *UserData) AddWebsocketConnection(conn *websocket.Conn) {
	if u == nil {
		log.Printf("[UserData.AddWebsocketConnection] error: UserData receiver is nil")
		return
	}

	u.Mutex.Lock()
	oldConn := u.Websocket
	u.Websocket = conn
	u.Mutex.Unlock()

	if oldConn != nil && oldConn != conn {
		if err := oldConn.Close(); err != nil {
			log.Printf("[UserData.AddWebsocketConnection] warn: failed to close previous websocket connection: %v", err)
		}
	}
}

func (u *UserData) SendToWebsocket(event *websocket_event.WsFromApplicationEvent) int {
	if u == nil {
		log.Printf("[UserData.SendToWebsocket] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	if event == nil {
		log.Printf("[UserData.SendToWebsocket] error: bad request, event payload is nil")
		return http.StatusBadRequest
	}

	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	if u.Websocket == nil {
		var userID uuid.UUID
		if u.Users != nil {
			userID = u.Users.ID
		}
		log.Printf("[UserData.SendToWebsocket] error: websocket connection is nil (user_id=%s, event=%q)", userID, event.Event)
		return http.StatusServiceUnavailable
	}

	if err := u.Websocket.WriteJSON(event); err != nil {
		var userID uuid.UUID
		if u.Users != nil {
			userID = u.Users.ID
		}
		log.Printf("[UserData.SendToWebsocket] error: failed to write JSON to websocket (user_id=%s, event=%q, err=%v)", userID, event.Event, err)
		return http.StatusInternalServerError
	}

	return http.StatusOK
}

func (u *UserData) AddSendMessage(ctx context.Context, msg *pg_models.ScheduledChat) int {
	if u == nil {
		log.Printf("[UserData.AddSendMessage] error: UserData receiver is nil")
		return http.StatusBadRequest
	}
	if msg == nil || msg.ID == uuid.Nil || msg.UserID == uuid.Nil {
		log.Printf("[UserData.AddSendMessage] error: bad request, invalid scheduled chat payload (msg=%+v)", msg)
		return http.StatusBadRequest
	}

	u.Mutex.Lock()
	if u.Users != nil && u.Users.ID != uuid.Nil && u.Users.ID != msg.UserID {
		u.Mutex.Unlock()
		log.Printf("[UserData.AddSendMessage] error: forbidden, user mismatch (cached_user_id=%s, msg_user_id=%s)", u.Users.ID, msg.UserID)
		return http.StatusForbidden
	}
	sendCh := u.SendMessage
	u.Mutex.Unlock()

	if sendCh == nil {
		log.Printf("[UserData.AddSendMessage] error: SendMessage channel is nil (msg_id=%s, user_id=%s)", msg.ID, msg.UserID)
		return http.StatusServiceUnavailable
	}

	if ctx == nil {
		ctx = context.Background()
	}

	select {
	case <-ctx.Done():
		log.Printf("[UserData.AddSendMessage] error: context cancelled before enqueueing message (msg_id=%s, err=%v)", msg.ID, ctx.Err())
		return http.StatusRequestTimeout
	case sendCh <- msg:
		return http.StatusOK
	}
}

func (u *UserData) AddNewScheduledChats(scheduledChatID string) int {
	if u == nil {
		log.Printf("[UserData.AddNewScheduledChats] error: UserData receiver is nil")
		return http.StatusBadRequest
	}

	if strings.TrimSpace(scheduledChatID) == "" {
		log.Printf("[UserData.AddNewScheduledChats] error: bad request, empty scheduled chat ID")
		return http.StatusBadRequest

	}

	if _, err := uuid.Parse(scheduledChatID); err != nil {
		log.Printf("[UserData.AddNewScheduledChats] error: bad request, invalid UUID format (scheduled_chat_id=%q, err=%v)", scheduledChatID, err)
		return http.StatusBadRequest
	}

	u.Mutex.RLock()
	ch := u.NewScheduledChats
	u.Mutex.RUnlock()

	if ch == nil {
		log.Printf("[UserData.AddNewScheduledChats] error: NewScheduledChats channel is nil (scheduled_chat_id=%s)", scheduledChatID)
		return http.StatusInternalServerError
	}

	ch <- scheduledChatID
	return http.StatusOK
}

// func (u *UserData) AddPhoneNumberChanged(phone_number string) int {
// 	if u == nil {
// 		log.Printf("Gagal memasukan data ")
// 	}

// 	if strings.TrimSpace(phone_number) == "" {
// 		log.Printf("[UserData.AddNewScheduledChats] error: bad request, empty scheduled chat ID")
// 		return http.StatusBadRequest

// 	}

// 	u.Mutex.RLock()
// 	ch := u.PhoneNumberChanged
// 	u.Mutex.RUnlock()

// 	if ch == nil {
// 		log.Printf("channel kosong")
// 		return http.StatusInternalServerError
// 	}

// 	ch <- phone_number
// 	return http.StatusOK
// }

func (u *UserData) SetCancelBotActive() {
	if u == nil {
		return
	}

	u.Mutex.Lock()
	defer u.Mutex.Unlock()

	u.CancelBotActive()
}
