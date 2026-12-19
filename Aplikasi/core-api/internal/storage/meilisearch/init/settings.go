package ms_init

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	ms_models "Murot-pa/core-api/internal/storage/meilisearch/models"
)

// Daftar atribut index "message". Sumbernya komentar di ms_models.Message
// (S = searchable, F = filterable, So = sortable).
var (
	messageSearchable = []string{
		"text", "chat_name", "sender_name", "nomor", "productive_reason",
	}
	messageFilterable = []string{
		"id", "user_id", "session_id", "chat_entities_id", "wa_message_id",
		"chat_jid", "sender_jid", "is_from_me", "is_bot_reply", "edited_at",
		"created_at", "kind", "relation", "chat_type", "urgency", "has_media",
		"transaction_id", "seen",
		"media.media_id", "media.category", "media.extension", "media.size_bytes",
	}
	messageSortable = []string{
		"edited_at", "media.size_bytes",
	}
)

// EnsureMessageIndex membuat index "message" (primary key "id") dan mengatur
// atribut search/filter/sort. Aman dipanggil berulang kali (idempotent).
//
// Dipakai REST API Meilisearch langsung (bukan SDK) supaya tidak tergantung
// perubahan signature SDK antar versi. Task Meilisearch berjalan async, jadi
// fungsi ini cukup memastikan permintaan diterima (HTTP 2xx).
func EnsureMessageIndex(ctx context.Context, host, key string) error {
	uid := ms_models.Message{}.IndexName()
	host = strings.TrimRight(host, "/")

	// Index yang sudah ada tidak masalah: Meilisearch hanya membuat task yang gagal (async).
	if err := msRequest(ctx, http.MethodPost, host+"/indexes", key, map[string]any{
		"uid":        uid,
		"primaryKey": "id",
	}); err != nil {
		return fmt.Errorf("buat index %q: %w", uid, err)
	}

	if err := msRequest(ctx, http.MethodPatch, host+"/indexes/"+uid+"/settings", key, map[string]any{
		"searchableAttributes": messageSearchable,
		"filterableAttributes": messageFilterable,
		"sortableAttributes":   messageSortable,
	}); err != nil {
		return fmt.Errorf("atur settings index %q: %w", uid, err)
	}

	return nil
}

func msRequest(ctx context.Context, method, url, key string, body any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 5 * time.Second}

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}

		resp, err := client.Do(req)
		if err == nil {
			respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
			lastErr = fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
			// 4xx (mis. key salah) tidak perlu diulang.
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return lastErr
			}
		} else {
			lastErr = err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return lastErr
}
