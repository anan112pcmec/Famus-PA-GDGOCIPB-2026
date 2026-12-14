package storage

import "github.com/meilisearch/meilisearch-go"

// NewMeili membuat client Meilisearch.
// TODO: buat index, atur searchable/filterable attributes setelah skema dokumen chat jadi.
func NewMeili(url, apiKey string) meilisearch.ServiceManager {
	return meilisearch.New(url, meilisearch.WithAPIKey(apiKey))
}
