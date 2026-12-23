package storage

import (
	"context"
	"fmt"

	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	mIO_models "Murot-pa/bot-whatsapp/internal/storage/minio/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type Consent = string

const (
	Yes Consent = "Yes"
	No  Consent = "No"
)

type Contract interface {
	CoreApiEndpointName() string
	Post(ctx context.Context) int
	Patch(ctx context.Context) int
	Get(ctx context.Context) (any, int)
	Delete(ctx context.Context) int
}

func TranslateToMultipleContractFromAny(ctx context.Context, d any) (*[]Contract, bool) {
	c, ok := d.([]Contract)
	return &c, ok
}

func TranslateSingleContract[T pg_models.Models | ms_models.Models | mIO_models.Models](ctx context.Context, c Contract) (T, bool) {
	d, ok := c.(any).(T)
	return d, ok
}

func TranslateMultipleContract[T pg_models.Models | ms_models.Models | mIO_models.Models](ctx context.Context, c []Contract, consent Consent) ([]T, error) {
	out := make([]T, 0, len(c))
	for _, el := range c {
		if d, ok := TranslateSingleContract[T](ctx, el); ok {
			out = append(out, d)
		} else if consent == Yes {
			return nil, fmt.Errorf("gagal: ada tipe yang tidak sesuai")
		}
	}

	return out, nil
}
