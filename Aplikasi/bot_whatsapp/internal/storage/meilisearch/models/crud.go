package ms_models

import (
	"context"
	"net/http"
	"strings"

	"Murot-pa/bot-whatsapp/internal/request"
)

func (m *Message) Post(ctx context.Context) int {
	if m.UserID == nil || strings.TrimSpace(*m.UserID) == "" ||
		m.WAMessageID == nil || strings.TrimSpace(*m.WAMessageID) == "" {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(m.CoreApiEndpointName()), m, m, nil)
}

func (m *Message) Update(ctx context.Context) int {
	if m.UserID == nil || strings.TrimSpace(*m.UserID) == "" ||
		(m.ID == nil || strings.TrimSpace(*m.ID) == "") && (m.WAMessageID == nil || strings.TrimSpace(*m.WAMessageID) == "") {
		return http.StatusBadRequest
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
