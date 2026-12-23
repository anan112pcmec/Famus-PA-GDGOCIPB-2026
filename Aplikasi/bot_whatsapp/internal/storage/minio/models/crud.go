package mIO_models

import (
	"context"
	"net/http"
	"strings"

	"Murot-pa/bot-whatsapp/internal/request"
)

func (m *Media) Post(ctx context.Context) int {
	if m.UserId == nil || strings.TrimSpace(*m.UserId) == "" ||
		m.Category == nil || strings.TrimSpace(*m.Category) == "" ||
		m.Extension == nil || strings.TrimSpace(*m.Extension) == "" {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPost, request.BuildURL(m.CoreApiEndpointName()), m, m)
}

func (m *Media) Patch(ctx context.Context) int {
	if m.UserId == nil || strings.TrimSpace(*m.UserId) == "" {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodPatch, request.BuildURL(m.CoreApiEndpointName()), m, m)
}

func (m *Media) Get(ctx context.Context) (any, int) {
	if m.UserId == nil || strings.TrimSpace(*m.UserId) == "" {
		return nil, http.StatusBadRequest
	}
	status := request.SendJSONRequest(ctx, http.MethodGet, request.BuildURL(m.CoreApiEndpointName()), m, m)
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, status
	}
	return *m, status
}

func (m *Media) Delete(ctx context.Context) int {
	if m.UserId == nil || strings.TrimSpace(*m.UserId) == "" {
		return http.StatusBadRequest
	}
	return request.SendJSONRequest(ctx, http.MethodDelete, request.BuildURL(m.CoreApiEndpointName()), m, nil)
}
