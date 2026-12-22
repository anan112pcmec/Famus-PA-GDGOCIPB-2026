// Package gemini = client minimal REST generateContent (tanpa SDK).
//
// Instruksi dikirim sebagai bagian prompt (bukan systemInstruction) dan jawaban JSON
// di-parse dari teks, karena model Gemma lewat Gemini API menolak systemInstruction
// dan JSON mode.
package gemini

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://generativelanguage.googleapis.com/v1beta"

var (
	ErrKeyRejected = errors.New("gemini: key ditolak")
	ErrRateLimited = errors.New("gemini: kuota habis")
)

type Client struct {
	BaseURL string
	apiKey  string
	http    *http.Client
}

func New(apiKey string) *Client {
	return &Client{BaseURL: defaultBaseURL, apiKey: apiKey, http: &http.Client{Timeout: 60 * time.Second}}
}

// Part = satu potongan prompt: teks atau media (inline).
type Part struct {
	Text string
	Mime string // kalau Data diisi
	Data []byte
}

func Text(s string) Part { return Part{Text: s} }

func (p Part) MarshalJSON() ([]byte, error) {
	if p.Data != nil {
		return json.Marshal(map[string]any{"inline_data": map[string]string{
			"mime_type": p.Mime, "data": base64.StdEncoding.EncodeToString(p.Data),
		}})
	}
	return json.Marshal(map[string]string{"text": p.Text})
}

type content struct {
	Parts []Part `json:"parts"`
}

// Generate mengirim prompt ke `model` dan mengembalikan teks jawabannya.
func (c *Client) Generate(ctx context.Context, model string, parts ...Part) (string, error) {
	body, err := json.Marshal(map[string]any{"contents": []content{{Parts: parts}}})
	if err != nil {
		return "", err
	}
	endpoint := c.BaseURL + "/models/" + url.PathEscape(model) + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey) // di header, supaya key tidak masuk log URL

	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("gemini: %w", err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return "", ErrKeyRejected
	case http.StatusTooManyRequests:
		return "", ErrRateLimited
	default:
		return "", fmt.Errorf("gemini: status %d", res.StatusCode)
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Candidates) == 0 {
		return "", errors.New("gemini: jawaban kosong")
	}
	var text strings.Builder
	for _, p := range out.Candidates[0].Content.Parts {
		text.WriteString(p.Text)
	}
	return text.String(), nil
}

// Ping = uji binding key + model dengan prompt sederhana.
func (c *Client) Ping(ctx context.Context, model string) error {
	_, err := c.Generate(ctx, model, Text("Balas satu kata: OK"))
	return err
}
