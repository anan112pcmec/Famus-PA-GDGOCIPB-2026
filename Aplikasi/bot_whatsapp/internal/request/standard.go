package request

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	config_cache "Murot-pa/bot-whatsapp/internal/cache/config"
)

var DefaultHTTPClient = &http.Client{
	Timeout: 15 * time.Second,
}

func BuildURL(endpoint string) string {
	base := strings.TrimRight(config_cache.CoreAPIURL, "/")
	path := "/" + strings.TrimLeft(endpoint, "/")
	return base + path
}

type apiResponseEnvelope struct {
	Services        string          `json:"services"`
	Pesan           string          `json:"pesan"`
	ResponsePayload json.RawMessage `json:"response_payload"`
}

func SendJSONRequest(ctx context.Context, method, url string, body any, out any) int {
	payload, err := json.Marshal(body)
	if err != nil {
		log.Printf("[SendJSONRequest] %s %s | marshal body error: %v", method, url, err)
		return http.StatusBadRequest
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
	if err != nil {
		log.Printf("[SendJSONRequest] %s %s | build request error: %v", method, url, err)
		return http.StatusInternalServerError
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := DefaultHTTPClient.Do(req)
	if err != nil {
		log.Printf("[SendJSONRequest] %s %s | do request error: %v", method, url, err)
		return http.StatusBadGateway
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		log.Printf("[SendJSONRequest] %s %s | status=%d | body=%s",
			method, url, resp.StatusCode, strings.TrimSpace(string(errBody)))
		return resp.StatusCode
	}

	if out != nil && resp.StatusCode != http.StatusNoContent {
		var env apiResponseEnvelope
		if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
			log.Printf("[SendJSONRequest] %s %s | status=%d | decode envelope error: %v",
				method, url, resp.StatusCode, err)
			return http.StatusUnprocessableEntity
		}

		// Jika response_payload kosong/null, tidak perlu unmarshal ke out
		if len(env.ResponsePayload) > 0 && string(env.ResponsePayload) != "null" {
			if err := json.Unmarshal(env.ResponsePayload, out); err != nil {
				log.Printf("[SendJSONRequest] %s %s | status=%d | decode payload error: %v",
					method, url, resp.StatusCode, err)
				return http.StatusUnprocessableEntity
			}
		}
	}

	return resp.StatusCode
}
