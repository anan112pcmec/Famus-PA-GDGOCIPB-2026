package request

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	neturl "net/url"
	"strconv"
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

func SendJSONRequest(ctx context.Context, method, url string, body any, out any, limit *int) int {
	var reqBody io.Reader
	isGet := strings.EqualFold(method, http.MethodGet)

	if isGet {
		var params map[string]any
		if body != nil {
			payload, err := json.Marshal(body)
			if err != nil {
				log.Printf("[SendJSONRequest] %s %s | marshal query body error: %v", method, url, err)
				return http.StatusBadRequest
			}

			dec := json.NewDecoder(bytes.NewReader(payload))
			dec.UseNumber()
			if err := dec.Decode(&params); err != nil {
				log.Printf("[SendJSONRequest] %s %s | decode query body error: %v", method, url, err)
				return http.StatusBadRequest
			}
		}

		parsedURL, err := neturl.Parse(url)
		if err != nil {
			log.Printf("[SendJSONRequest] %s %s | parse url error: %v", method, url, err)
			return http.StatusInternalServerError
		}

		q := parsedURL.Query()
		for k, v := range params {
			switch val := v.(type) {
			case nil:
				continue
			case string:
				if val == "" || val == "00000000-0000-0000-0000-000000000000" {
					continue
				}
				q.Set(k, val)
			case bool:
				q.Set(k, strconv.FormatBool(val))
			case json.Number:
				q.Set(k, val.String())
			case []any:
				var vals []string
				for _, item := range val {
					switch elem := item.(type) {
					case nil:
						continue
					case string:
						if elem != "" {
							vals = append(vals, elem)
						}
					case bool:
						vals = append(vals, strconv.FormatBool(elem))
					case json.Number:
						vals = append(vals, elem.String())
					default:
						if b, err := json.Marshal(elem); err == nil && len(b) > 0 {
							vals = append(vals, string(b))
						}
					}
				}
				if len(vals) > 0 {
					q[k] = vals
				}
			default:
				if b, err := json.Marshal(val); err == nil && len(b) > 0 {
					q.Set(k, string(b))
				}
			}
		}

		limitVal := 0
		if limit != nil {
			limitVal = *limit
		}
		q.Set("limit", strconv.Itoa(limitVal))

		parsedURL.RawQuery = q.Encode()
		url = parsedURL.String()
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			log.Printf("[SendJSONRequest] %s %s | marshal body error: %v", method, url, err)
			return http.StatusBadRequest
		}
		reqBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		log.Printf("[SendJSONRequest] %s %s | build request error: %v", method, url, err)
		return http.StatusInternalServerError
	}
	if !isGet {
		req.Header.Set("Content-Type", "application/json")
	}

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
