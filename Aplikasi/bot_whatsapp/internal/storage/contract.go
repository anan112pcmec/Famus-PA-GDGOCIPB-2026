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
	EndpointName() string
	Post(ctx context.Context) error
	Patch(ctx context.Context) error
	Get(ctx context.Context) (error, Contract)
	Delete(ctx context.Context) error
}

func TranslateSingleContract[T pg_models.Models | ms_models.Models | mIO_models.Models](ctx context.Context, c Contract) (T, bool) {
	d, ok := c.(any).(T)
	return d, ok
}

func TranslateMultipleContract[T pg_models.Models | ms_models.Models | mIO_models.Models](ctx context.Context, c []Contract, consent Consent) ([]T, error) {
	var out []T = make([]T, len(c))
	for _, el := range c {
		if d, e := TranslateSingleContract[T](ctx, el); e {
			out = append(out, d)
		} else {
			if consent == Yes {
				return out, fmt.Errorf("Gagal ada tipe yang tidak sesuai")
			}
		}
	}

	return out, nil
}
