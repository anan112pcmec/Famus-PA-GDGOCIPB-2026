package ms_models

import (
	"context"
	"log"
	"net/http"
	"strings"

	"Murot-pa/bot-whatsapp/internal/request"
)

func (m *Message) Post(ctx context.Context) int {
	endpoint := m.CoreApiEndpointName()
	url := request.BuildURL(endpoint)

	if m.UserID == nil || strings.TrimSpace(*m.UserID) == "" {
		log.Printf("[Message.Post] gagal validasi: UserID nil atau kosong (endpoint=%s, url=%s)", endpoint, url)
		return http.StatusBadRequest
	}

	if m.WAMessageID == nil || strings.TrimSpace(*m.WAMessageID) == "" {
		log.Printf("[Message.Post] gagal validasi: WAMessageID nil atau kosong (user_id=%s, endpoint=%s, url=%s)", *m.UserID, endpoint, url)
		return http.StatusBadRequest
	}

	statusCode := request.SendJSONRequest(ctx, http.MethodPost, url, m, m, nil)
	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
		log.Printf("[Message.Post] request gagal (status=%d, user_id=%s, wa_message_id=%s, endpoint=%s, url=%s)",
			statusCode, *m.UserID, *m.WAMessageID, endpoint, url)
	}

	return statusCode
}
func (m *Message) Patch(ctx context.Context) int {
	if m.ID == nil || strings.TrimSpace(*m.ID) == "" {
		if err := m.GenerateID(); err != nil {
			return http.StatusBadRequest
		}
	}

	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(m.CoreApiEndpointName()), m, m, nil)
}

func (m *Message) Get(ctx context.Context) ([]Message, int) {
	if m.UserID == nil || strings.TrimSpace(*m.UserID) == "" {
		return nil, http.StatusBadRequest
	}
	var buff []Message
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(m.CoreApiEndpointName()), m, &buff, m.Limit)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}

	return buff, status
}

func (m *Message) Delete(ctx context.Context) int {
	if m.UserID == nil || strings.TrimSpace(*m.UserID) == "" ||
		(m.ID == nil || strings.TrimSpace(*m.ID) == "") && (m.WAMessageID == nil || strings.TrimSpace(*m.WAMessageID) == "") {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(m.CoreApiEndpointName()), m, nil, nil)
}
