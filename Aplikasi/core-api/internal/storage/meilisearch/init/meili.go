package ms_init

import (
	"context"

	"github.com/meilisearch/meilisearch-go"

	ms_models "Murot-pa/core-api/internal/storage/meilisearch/models"
)

// NewMeili membuat client Index Manager .
// TODO: buat index, atur searchable/filterable attributes setelah skema dokumen chat jadi.
func NewIndexManager(ctx context.Context, c meilisearch.ServiceManager) meilisearch.IndexManager {
	return c.Index(ms_models.Message{}.IndexName())
}
