package bot

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

func CountToken(key, model, mime string, media []byte) (int, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return 0, fmt.Errorf("buat client: %w", err)
	}

	contents := []*genai.Content{
		genai.NewContentFromParts(
			[]*genai.Part{genai.NewPartFromBytes(media, mime)},
			genai.RoleUser,
		),
	}

	resp, err := client.Models.CountTokens(ctx, model, contents, nil)
	if err != nil {
		return 0, fmt.Errorf("hitung token: %w", err)
	}

	return int(resp.TotalTokens), nil
}
