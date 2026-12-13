// Package processor = HTTP client dari bot ke Message-Processor-API.
package processor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// IncomingMessage adalah payload sementara bot -> processor.
// TODO: samakan dengan kontrak API processor kalau skemanya sudah jadi.
type IncomingMessage struct {
	ID        string    `json:"id"`
	Chat      string    `json:"chat"`   // JID kontak/grup/komunitas
	Sender    string    `json:"sender"` // JID pengirim
	IsGroup   bool      `json:"is_group"`
	FromMe    bool      `json:"from_me"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// SendMessage meneruskan pesan masuk ke processor untuk diklasifikasi & diindeks.
func (c *Client) SendMessage(ctx context.Context, msg IncomingMessage) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/v1/ingest/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("processor responded %d", resp.StatusCode)
	}
	return nil
}
