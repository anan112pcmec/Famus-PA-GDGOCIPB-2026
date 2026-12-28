package pg_models

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/request"
)

// --- Users ---
func (u *Users) Post(ctx context.Context) int {
	if u.Email == nil || strings.TrimSpace(*u.Email) == "" || u.PasswordHash == nil || strings.TrimSpace(*u.PasswordHash) == "" {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *Users) Patch(ctx context.Context) int {
	if u.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *Users) Get(ctx context.Context) ([]Users, int) {
	var buff []Users
	fmt.Println("Akan melakukan request ke: ", request.BuildURL(u.CoreApiEndpointName()))
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, &buff, u.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (u *Users) Delete(ctx context.Context) int {
	if u.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil, nil)
}

// --- AuthSession ---
func (a *AuthSession) Post(ctx context.Context) int {
	if a.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(a.CoreApiEndpointName()), a, a, nil)
}
func (a *AuthSession) Patch(ctx context.Context) int {
	if a.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(a.CoreApiEndpointName()), a, a, nil)
}
func (a *AuthSession) Get(ctx context.Context) ([]AuthSession, int) {
	var buff []AuthSession
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(a.CoreApiEndpointName()), a, &buff, a.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (a *AuthSession) Delete(ctx context.Context) int {
	if a.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(a.CoreApiEndpointName()), a, nil, nil)
}

// --- UserAICredential ---
func (u *UserAICredential[byte]) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserAICredential[byte]) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserAICredential[byte]) Get(ctx context.Context) ([]UserAICredential[byte], int) {
	var buff []UserAICredential[byte]
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, &buff, u.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (u *UserAICredential[byte]) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil, nil)
}

// --- BotSession ---
func (b *BotSession) Post(ctx context.Context) int {
	if b.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(b.CoreApiEndpointName()), b, b, nil)
}
func (b *BotSession) Patch(ctx context.Context) int {
	if b.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(b.CoreApiEndpointName()), b, b, nil)
}
func (b *BotSession) Get(ctx context.Context) ([]BotSession, int) {
	var buff []BotSession
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(b.CoreApiEndpointName()), b, &buff, b.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (b *BotSession) Delete(ctx context.Context) int {
	if b.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(b.CoreApiEndpointName()), b, nil, nil)
}

// --- ConsentLog ---
func (c *ConsentLog) Post(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(c.CoreApiEndpointName()), c, c, nil)
}
func (c *ConsentLog) Patch(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(c.CoreApiEndpointName()), c, c, nil)
}
func (c *ConsentLog) Get(ctx context.Context) ([]ConsentLog, int) {
	var buff []ConsentLog
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(c.CoreApiEndpointName()), c, &buff, c.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (c *ConsentLog) Delete(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(c.CoreApiEndpointName()), c, nil, nil)
}

// --- UserConstraintPrompt ---
func (u *UserConstraintPrompt) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserConstraintPrompt) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserConstraintPrompt) Get(ctx context.Context) ([]UserConstraintPrompt, int) {
	var buff []UserConstraintPrompt
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, &buff, u.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (u *UserConstraintPrompt) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil, nil)
}

// --- UserSettings ---
func (u *UserSettings) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserSettings) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserSettings) Get(ctx context.Context) ([]UserSettings, int) {
	var buff []UserSettings
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, &buff, u.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (u *UserSettings) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil, nil)
}

// --- PrivacyRelationExclusion ---
func (p *PrivacyRelationExclusion) Post(ctx context.Context) int {
	if p.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(p.CoreApiEndpointName()), p, p, nil)
}
func (p *PrivacyRelationExclusion) Patch(ctx context.Context) int {
	if p.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(p.CoreApiEndpointName()), p, p, nil)
}
func (p *PrivacyRelationExclusion) Get(ctx context.Context) ([]PrivacyRelationExclusion, int) {
	var buff []PrivacyRelationExclusion
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(p.CoreApiEndpointName()), p, &buff, p.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (p *PrivacyRelationExclusion) Delete(ctx context.Context) int {
	if p.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(p.CoreApiEndpointName()), p, nil, nil)
}

// --- ChatEntities ---
func (c *ChatEntities) Post(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(c.CoreApiEndpointName()), c, c, nil)
}
func (c *ChatEntities) Patch(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(c.CoreApiEndpointName()), c, c, nil)
}
func (c *ChatEntities) Get(ctx context.Context) ([]ChatEntities, int) {
	var buff []ChatEntities
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(c.CoreApiEndpointName()), c, &buff, c.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (c *ChatEntities) Delete(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(c.CoreApiEndpointName()), c, nil, nil)
}

// --- ScheduledChat ---
func (s *ScheduledChat) Post(ctx context.Context) int {
	if s.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(s.CoreApiEndpointName()), s, s, nil)
}
func (s *ScheduledChat) Patch(ctx context.Context) int {
	if s.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(s.CoreApiEndpointName()), s, s, nil)
}
func (s *ScheduledChat) Get(ctx context.Context) ([]ScheduledChat, int) {
	var buff []ScheduledChat
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(s.CoreApiEndpointName()), s, &buff, s.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (s *ScheduledChat) Delete(ctx context.Context) int {
	if s.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(s.CoreApiEndpointName()), s, nil, nil)
}

// --- Transaction ---
func (t *Transaction) Post(ctx context.Context) int {
	if t.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(t.CoreApiEndpointName()), t, t, nil)
}
func (t *Transaction) Patch(ctx context.Context) int {
	if t.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(t.CoreApiEndpointName()), t, t, nil)
}
func (t *Transaction) Get(ctx context.Context) ([]Transaction, int) {
	var buff []Transaction
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(t.CoreApiEndpointName()), t, &buff, t.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (t *Transaction) Delete(ctx context.Context) int {
	if t.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(t.CoreApiEndpointName()), t, nil, nil)
}

// --- UserModelPreference ---
func (u *UserModelPreference) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserModelPreference) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u, nil)
}
func (u *UserModelPreference) Get(ctx context.Context) ([]UserModelPreference, int) {
	var buff []UserModelPreference
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, &buff, u.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
func (u *UserModelPreference) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil, nil)
}

// --------- Hanya Boleh Get(Read) untuk model rate limit

func (m *ModelRateLimit) Get(ctx context.Context) ([]ModelRateLimit, int) {
	var buff []ModelRateLimit
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(m.CoreApiEndpointName()), m, &buff, m.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return buff, status
}
