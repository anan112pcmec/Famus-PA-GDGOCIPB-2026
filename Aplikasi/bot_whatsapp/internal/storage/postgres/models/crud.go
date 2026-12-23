package pg_models

import (
	"context"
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
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *Users) Patch(ctx context.Context) int {
	if u.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *Users) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, u)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *u, status
}
func (u *Users) Delete(ctx context.Context) int {
	if u.ID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil)
}

// --- AuthSession ---
func (a *AuthSession) Post(ctx context.Context) int {
	if a.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(a.CoreApiEndpointName()), a, a)
}
func (a *AuthSession) Patch(ctx context.Context) int {
	if a.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(a.CoreApiEndpointName()), a, a)
}
func (a *AuthSession) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(a.CoreApiEndpointName()), a, a)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *a, status
}
func (a *AuthSession) Delete(ctx context.Context) int {
	if a.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(a.CoreApiEndpointName()), a, nil)
}

// --- UserAICredential ---
func (u *UserAICredential[byte]) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserAICredential[byte]) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserAICredential[byte]) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, u)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *u, status
}
func (u *UserAICredential[byte]) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil)
}

// --- BotSession ---
func (b *BotSession) Post(ctx context.Context) int {
	if b.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(b.CoreApiEndpointName()), b, b)
}
func (b *BotSession) Patch(ctx context.Context) int {
	if b.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(b.CoreApiEndpointName()), b, b)
}
func (b *BotSession) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(b.CoreApiEndpointName()), b, b)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *b, status
}
func (b *BotSession) Delete(ctx context.Context) int {
	if b.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(b.CoreApiEndpointName()), b, nil)
}

// --- ConsentLog ---
func (c *ConsentLog) Post(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(c.CoreApiEndpointName()), c, c)
}
func (c *ConsentLog) Patch(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(c.CoreApiEndpointName()), c, c)
}
func (c *ConsentLog) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(c.CoreApiEndpointName()), c, c)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *c, status
}
func (c *ConsentLog) Delete(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(c.CoreApiEndpointName()), c, nil)
}

// --- UserConstraintPrompt ---
func (u *UserConstraintPrompt) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserConstraintPrompt) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserConstraintPrompt) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, u)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *u, status
}
func (u *UserConstraintPrompt) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil)
}

// --- UserSettings ---
func (u *UserSettings) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserSettings) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserSettings) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, u)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *u, status
}
func (u *UserSettings) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil)
}

// --- PrivacyRelationExclusion ---
func (p *PrivacyRelationExclusion) Post(ctx context.Context) int {
	if p.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(p.CoreApiEndpointName()), p, p)
}
func (p *PrivacyRelationExclusion) Patch(ctx context.Context) int {
	if p.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(p.CoreApiEndpointName()), p, p)
}
func (p *PrivacyRelationExclusion) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(p.CoreApiEndpointName()), p, p)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *p, status
}
func (p *PrivacyRelationExclusion) Delete(ctx context.Context) int {
	if p.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(p.CoreApiEndpointName()), p, nil)
}

// --- ChatEntities ---
func (c *ChatEntities) Post(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(c.CoreApiEndpointName()), c, c)
}
func (c *ChatEntities) Patch(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(c.CoreApiEndpointName()), c, c)
}
func (c *ChatEntities) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(c.CoreApiEndpointName()), c, c)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *c, status
}
func (c *ChatEntities) Delete(ctx context.Context) int {
	if c.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(c.CoreApiEndpointName()), c, nil)
}

// --- ScheduledChat ---
func (s *ScheduledChat) Post(ctx context.Context) int {
	if s.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(s.CoreApiEndpointName()), s, s)
}
func (s *ScheduledChat) Patch(ctx context.Context) int {
	if s.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(s.CoreApiEndpointName()), s, s)
}
func (s *ScheduledChat) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(s.CoreApiEndpointName()), s, s)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *s, status
}
func (s *ScheduledChat) Delete(ctx context.Context) int {
	if s.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(s.CoreApiEndpointName()), s, nil)
}

// --- Transaction ---
func (t *Transaction) Post(ctx context.Context) int {
	if t.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(t.CoreApiEndpointName()), t, t)
}
func (t *Transaction) Patch(ctx context.Context) int {
	if t.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(t.CoreApiEndpointName()), t, t)
}
func (t *Transaction) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(t.CoreApiEndpointName()), t, t)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *t, status
}
func (t *Transaction) Delete(ctx context.Context) int {
	if t.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(t.CoreApiEndpointName()), t, nil)
}

// --- UserModelPreference ---
func (u *UserModelPreference) Post(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserModelPreference) Patch(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(u.CoreApiEndpointName()), u, u)
}
func (u *UserModelPreference) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(u.CoreApiEndpointName()), u, u)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *u, status
}
func (u *UserModelPreference) Delete(ctx context.Context) int {
	if u.UserID == uuid.Nil {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(u.CoreApiEndpointName()), u, nil)
}

// --------- Hanya Boleh Get(Read) untuk model rate limit

func (m *ModelRateLimit) Get(ctx context.Context) (any, int) {
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(m.CoreApiEndpointName()), m, m)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *m, status
}
