// Package ai = pembungkus Gemini untuk klasifikasi, ringkasan, dan chat assistant.
package ai

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

// Client sengaja kecil; tambahkan method (Classify, Summarize, ExtractTransaction, ...) saat flow-nya dibuat.
type Client interface {
	Generate(ctx context.Context, prompt string) (string, error)
}

type gemini struct {
	client *genai.Client
	model  string
}

// NewGemini membuat client Gemini. apiKey bisa milik sistem (buffer) atau milik user (per-request).
func NewGemini(ctx context.Context, apiKey, model string) (Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("gemini api key kosong")
	}
	c, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}
	return &gemini{client: c, model: model}, nil
}

func (g *gemini) Generate(ctx context.Context, prompt string) (string, error) {
	resp, err := g.client.Models.GenerateContent(ctx, g.model, genai.Text(prompt), nil)
	if err != nil {
		return "", err
	}
	return resp.Text(), nil
}
