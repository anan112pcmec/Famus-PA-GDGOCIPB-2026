package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"Murot-pa/bot-whatsapp/internal/enums"
	mio "Murot-pa/bot-whatsapp/internal/models/mio"
	ms "Murot-pa/bot-whatsapp/internal/models/ms"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

// TODO: samakan semua path di bawah dengan router core-api.
const (
	pathUsers            = "/api/v1/internal/users/"
	pathAICredential     = "/api/v1/internal/user-ai-credentials/"
	pathSettings         = "/api/v1/internal/user-settings/"
	pathConstraintPrompt = "/api/v1/internal/user-constraint-prompt/"
	pathBotSessions      = "/api/v1/internal/bot-sessions"
	pathModelPreference  = "/api/v1/internal/user-model-preference/"
	pathModelRateLimits  = "/api/v1/internal/model-rate-limits"
	pathChatEntities     = "/api/v1/internal/chat-entities"
	pathScheduledChats   = "/api/v1/internal/scheduled-chats"
	pathExclusions       = "/api/v1/internal/privacy-relation-exclusions"
	pathMessages         = "/api/v1/internal/messages"
	pathMedia            = "/api/v1/internal/media/objects"
	pathEmail            = "/api/v1/internal/notifications/email"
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

func (c *Client) ModelPreference(ctx context.Context, userID string) (pg.UserModelPreference, error) {
	return get[pg.UserModelPreference](ctx, c, pathModelPreference+url.PathEscape(userID))
}

func (c *Client) ModelRateLimits(ctx context.Context) ([]pg.ModelRateLimit, error) {
	return get[[]pg.ModelRateLimit](ctx, c, pathModelRateLimits)
}

// list: 404 dianggap daftar kosong.
func list[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	out, err := get[[]T](ctx, c, path)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	return out, err
}

func (c *Client) ChatEntities(ctx context.Context, userID string) ([]pg.ChatEntities, error) {
	return list[pg.ChatEntities](ctx, c, pathChatEntities+"?user_id="+url.QueryEscape(userID))
}

func (c *Client) PrivacyExclusions(ctx context.Context, userID string) ([]pg.PrivacyRelationExclusion, error) {
	return list[pg.PrivacyRelationExclusion](ctx, c, pathExclusions+"?user_id="+url.QueryEscape(userID))
}

// ScheduledToday mengambil scheduled chat yang berlaku hari ini.
func (c *Client) ScheduledToday(ctx context.Context, userID string) ([]pg.ScheduledChat, error) {
	return list[pg.ScheduledChat](ctx, c, pathScheduledChats+"/today?user_id="+url.QueryEscape(userID))
}

func (c *Client) MarkScheduledTaken(ctx context.Context, userID string, ids []string, at time.Time) error {
	return c.do(ctx, http.MethodPatch, pathScheduledChats+"/last-taken", map[string]any{
		"user_id": userID, "ids": ids, "last_taked_at": at,
	}, nil)
}

// SessionsByStatus: daftar bot_sessions semua user dengan status tertentu.
func (c *Client) SessionsByStatus(ctx context.Context, status string) ([]pg.BotSession, error) {
	return list[pg.BotSession](ctx, c, pathBotSessions+"?status="+url.QueryEscape(status))
}

// SaveChatEntities menyimpan hasil klasifikasi; response = entitas yang tersimpan (lengkap dengan id).
func (c *Client) SaveChatEntities(ctx context.Context, userID string, in []pg.ChatEntities) ([]pg.ChatEntities, error) {
	var out []pg.ChatEntities
	err := c.do(ctx, http.MethodPost, pathChatEntities+"/batch", map[string]any{"user_id": userID, "entities": in}, &out)
	return out, err
}

func (c *Client) CreateMessage(ctx context.Context, m ms.Message) error {
	return c.do(ctx, http.MethodPost, pathMessages, m, nil)
}

func (c *Client) UpdateMessage(ctx context.Context, id string, m ms.Message) error {
	return c.do(ctx, http.MethodPatch, pathMessages+"/"+url.PathEscape(id), m, nil)
}

// DeleteMessage: data tidak ada di core-api = dianggap selesai.
func (c *Client) DeleteMessage(ctx context.Context, id string) error {
	err := c.do(ctx, http.MethodDelete, pathMessages+"/"+url.PathEscape(id), nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// UploadMedia minta presigned URL ke core-api lalu PUT isi file ke storage.
func (c *Client) UploadMedia(ctx context.Context, m mio.Media, mime string, data []byte) (mio.Media, error) {
	var out mio.Media
	if err := c.do(ctx, http.MethodPost, pathMedia, m, &out); err != nil {
		return out, err
	}
	if out.PresignedPutUrl == nil || *out.PresignedPutUrl == "" {
		return out, errors.New("core-api: presigned_url kosong")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, *out.PresignedPutUrl, bytes.NewReader(data))
	if err != nil {
		return out, err
	}
	req.Header.Set("Content-Type", mime)
	res, err := (&http.Client{Timeout: 2 * time.Minute}).Do(req)
	if err != nil {
		return out, fmt.Errorf("upload media: %w", err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	if res.StatusCode >= 300 {
		return out, fmt.Errorf("upload media: status %d", res.StatusCode)
	}
	return out, nil
}

// SendEmail meminta core-api mengirim email notifikasi ke user.
func (c *Client) SendEmail(ctx context.Context, userID, template string) error {
	return c.do(ctx, http.MethodPost, pathEmail, map[string]string{"user_id": userID, "template": template}, nil)
}
