package ms_models

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/meilisearch/meilisearch-go"
)

func (m *Message) Create(ctx context.Context, idx meilisearch.IndexManager) int {
	if m == nil {
		log.Printf("[Message.Create] gagal validasi: receiver Message nil")
		return http.StatusBadRequest
	}

	if m.UserID == nil || strings.TrimSpace(*m.UserID) == "" {
		log.Printf("[Message.Create] gagal validasi: UserID nil atau kosong")
		return http.StatusBadRequest
	}

	if m.WAMessageID == nil || strings.TrimSpace(*m.WAMessageID) == "" {
		log.Printf("[Message.Create] gagal validasi: WAMessageID nil atau kosong (user_id=%s)", *m.UserID)
		return http.StatusBadRequest
	}

	idn := *m.UserID + "_" + *m.WAMessageID + "_"
	m.ID = &idn

	primaryKey := m.PrimaryKey()
	if _, err := idx.AddDocuments(ctx, []Message{*m}, &meilisearch.DocumentOptions{
		PrimaryKey: meilisearch.StringPtr(primaryKey),
	}); err != nil {
		log.Printf("[Message.Create] gagal tambah dokumen ke Meilisearch (id=%s, user_id=%s, wa_message_id=%s, primary_key=%s, err=%v)",
			idn, *m.UserID, *m.WAMessageID, primaryKey, err)
		return http.StatusInternalServerError
	}

	return http.StatusCreated
}

func (m *Message) Read(ctx context.Context, idx meilisearch.IndexManager, limit int64) (int, []Message) {
	if m == nil {
		return http.StatusBadRequest, nil
	}

	filters := make([]string, 0, 16)
	if m.ID != nil && *m.ID != "" {
		filters = append(filters, fmt.Sprintf("id = %q", *m.ID))
	}
	if m.UserID != nil && *m.UserID != "" {
		filters = append(filters, fmt.Sprintf("user_id = %q", *m.UserID))
	}
	if m.WAMessageID != nil && *m.WAMessageID != "" {
		filters = append(filters, fmt.Sprintf("wa_message_id = %q", *m.WAMessageID))
	}
	if m.SessionID != nil && *m.SessionID != "" {
		filters = append(filters, fmt.Sprintf("session_id = %q", *m.SessionID))
	}
	if m.ChatJID != nil && *m.ChatJID != "" {
		filters = append(filters, fmt.Sprintf("chat_jid = %q", *m.ChatJID))
	}
	if m.ChatEntitiesID != nil && *m.ChatEntitiesID != "" {
		filters = append(filters, fmt.Sprintf("chat_entities_id = %q", *m.ChatEntitiesID))
	}
	if m.Kind != nil && *m.Kind != "" {
		filters = append(filters, fmt.Sprintf("kind = %q", *m.Kind))
	}
	if m.Relation != nil && *m.Relation != "" {
		filters = append(filters, fmt.Sprintf("relation = %q", *m.Relation))
	}
	if m.SenderJID != nil && *m.SenderJID != "" {
		filters = append(filters, fmt.Sprintf("sender_jid = %q", *m.SenderJID))
	}
	if m.IsFromMe != nil {
		filters = append(filters, fmt.Sprintf("is_from_me = %t", *m.IsFromMe))
	}
	if m.IsBotReply != nil {
		filters = append(filters, fmt.Sprintf("is_bot_reply = %t", *m.IsBotReply))
	}
	if m.ChatType != nil && *m.ChatType != "" {
		filters = append(filters, fmt.Sprintf("chat_type = %q", *m.ChatType))
	}
	if m.Urgency != nil && *m.Urgency != "" {
		filters = append(filters, fmt.Sprintf("urgency = %q", *m.Urgency))
	}
	if m.HasMedia != nil {
		filters = append(filters, fmt.Sprintf("has_media = %t", *m.HasMedia))
	}
	if m.TransactionID != nil && *m.TransactionID != "" {
		filters = append(filters, fmt.Sprintf("transaction_id = %q", *m.TransactionID))
	}
	if m.Seen != nil {
		filters = append(filters, fmt.Sprintf("seen = %t", *m.Seen))
	}
	if m.EditedAt != nil {
		filters = append(filters, fmt.Sprintf("edited_at = %q", *m.EditedAt))
	}
	if m.CreatedAt != nil {
		filters = append(filters, fmt.Sprintf("created_at = %q", *m.CreatedAt))
	}

	query := ""
	if m.Text != nil && *m.Text != "" {
		query = *m.Text
	} else if m.ChatName != nil && *m.ChatName != "" {
		query = *m.ChatName
	} else if m.SenderName != nil && *m.SenderName != "" {
		query = *m.SenderName
	} else if m.Nomor != nil && *m.Nomor != "" {
		query = *m.Nomor
	} else if m.ProductiveReason != nil && *m.ProductiveReason != "" {
		query = *m.ProductiveReason
	}

	req := &meilisearch.SearchRequest{}
	if limit > 0 {
		req.Limit = limit
	}
	if len(filters) > 0 {
		req.Filter = strings.Join(filters, " AND ")
	}

	resp, err := idx.Search(ctx, query, req)
	if err != nil {
		return http.StatusInternalServerError, nil
	}

	if len(resp.Hits) == 0 {
		return http.StatusNotFound, nil
	}

	results := make([]Message, 0, len(resp.Hits))
	for _, hit := range resp.Hits {
		raw, err := json.Marshal(hit)
		if err != nil {
			return http.StatusInternalServerError, nil
		}
		var item Message
		if err := json.Unmarshal(raw, &item); err != nil {
			return http.StatusInternalServerError, nil
		}
		results = append(results, item)
	}

	return http.StatusOK, results
}

func (m *Message) Update(ctx context.Context, idx meilisearch.IndexManager) int {
	if m == nil || m.UserID == nil || strings.TrimSpace(*m.UserID) == "" || m.WAMessageID == nil || strings.TrimSpace(*m.WAMessageID) == "" {
		return http.StatusBadRequest
	}

	idn := *m.UserID + "_" + *m.WAMessageID + "_"
	m.ID = &idn

	var existing Message
	if err := idx.GetDocument(ctx, *m.ID, nil, &existing); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") || strings.Contains(err.Error(), "document_not_found") {
			return http.StatusNotFound
		}
		return http.StatusInternalServerError
	}

	if _, err := idx.UpdateDocuments(ctx, []Message{*m}, &meilisearch.DocumentOptions{
		PrimaryKey: meilisearch.StringPtr(m.PrimaryKey()),
	}); err != nil {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}

func (m *Message) Delete(ctx context.Context, idx meilisearch.IndexManager) int {
	if m == nil || m.UserID == nil || strings.TrimSpace(*m.UserID) == "" || m.WAMessageID == nil || strings.TrimSpace(*m.WAMessageID) == "" {
		return http.StatusBadRequest
	}

	idn := *m.UserID + "_" + *m.WAMessageID + "_"
	m.ID = &idn

	var existing Message
	if err := idx.GetDocument(ctx, *m.ID, nil, &existing); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") || strings.Contains(err.Error(), "document_not_found") {
			return http.StatusNotFound
		}
		return http.StatusInternalServerError
	}

	if _, err := idx.DeleteDocument(ctx, *m.ID, nil); err != nil {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}
