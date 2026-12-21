package core

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"Murot-pa/bot-whatsapp/internal/enums"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

// TODO: samakan semua path di bawah dengan router core-api.
const (
	pathUsers            = "/api/v1/internal/users/"
	pathAICredential     = "/api/v1/internal/user-ai-credentials/"
	pathSettings         = "/api/v1/internal/user-settings/"
	pathConstraintPrompt = "/api/v1/internal/user-constraint-prompt/"
	pathBotSessions      = "/api/v1/internal/bot-sessions"
)

func get[T any](ctx context.Context, c *Client, path string) (T, error) {
	var out T
	err := c.do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

func (c *Client) User(ctx context.Context, userID string) (pg.Users, error) {
	return get[pg.Users](ctx, c, pathUsers+url.PathEscape(userID))
}

func (c *Client) AICredential(ctx context.Context, userID string) (pg.UserAICredential, error) {
	return get[pg.UserAICredential](ctx, c, pathAICredential+url.PathEscape(userID))
}

func (c *Client) Settings(ctx context.Context, userID string) (pg.UserSettings, error) {
	return get[pg.UserSettings](ctx, c, pathSettings+url.PathEscape(userID))
}

func (c *Client) ConstraintPrompt(ctx context.Context, userID string) (pg.UserConstraintPrompt, error) {
	return get[pg.UserConstraintPrompt](ctx, c, pathConstraintPrompt+url.PathEscape(userID))
}

func (c *Client) LatestSession(ctx context.Context, userID string) (pg.BotSession, error) {
	return get[pg.BotSession](ctx, c, pathBotSessions+"/latest?user_id="+url.QueryEscape(userID))
}

func (c *Client) CreateSession(ctx context.Context, s pg.BotSession) (pg.BotSession, error) {
	var out pg.BotSession
	err := c.do(ctx, http.MethodPost, pathBotSessions, s, &out)
	return out, err
}

// SetSessionStatus juga mengisi paired_at / ended_at sesuai status.
func (c *Client) SetSessionStatus(ctx context.Context, sessionID, status string) error {
	now := time.Now()
	body := map[string]any{"status": status}
	switch status {
	case enums.SessionPaired:
		body["paired_at"] = now
	case enums.SessionCanceled, enums.SessionUnpaired:
		body["ended_at"] = now
	}
	return c.do(ctx, http.MethodPatch, pathBotSessions+"/"+url.PathEscape(sessionID), body, nil)
}
