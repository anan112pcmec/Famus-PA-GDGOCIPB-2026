package rate_limit_cache

import (
	"context"
	"log"
	"math"
	"net/http"
	"strings"
	"sync"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type InternalModelRateLimitCache struct {
	Mutex                sync.RWMutex
	DeleteModelRateLimit chan string
	ModelRateLimitCache  map[string]*ModelRateLimit
}

func NewInternalModelRateLimitCache() *InternalModelRateLimitCache {
	return &InternalModelRateLimitCache{
		DeleteModelRateLimit: make(chan string, 100),
		ModelRateLimitCache:  make(map[string]*ModelRateLimit),
	}
}

func (i *InternalModelRateLimitCache) Add(d *pg_models.ModelRateLimit, m *ModelRateLimit) int {
	if i == nil {
		log.Printf("[InternalModelRateLimitCache.Add] error: cache receiver is nil")
		return http.StatusBadRequest
	}

	if d == nil || d.Model == nil || d.Tier == nil {
		log.Printf("[InternalModelRateLimitCache.Add] error: bad request, invalid payload or nil Model/Tier (payload=%+v)", d)
		return http.StatusBadRequest
	}

	modelVal := strings.TrimSpace(*d.Model)
	tierVal := strings.TrimSpace(*d.Tier)
	if modelVal == "" || tierVal == "" || !models_enums.ModelCheck(modelVal) || !models_enums.TierKeyCheck(tierVal) {
		log.Printf("[InternalModelRateLimitCache.Add] error: bad request, invalid Model or Tier value (model=%q, tier=%q)", *d.Model, *d.Tier)
		return http.StatusBadRequest
	}

	if m == nil {
		log.Printf("[InternalModelRateLimitCache.Add] error: bad request, ModelRateLimit entry is nil (model=%s, tier=%s)", modelVal, tierVal)
		return http.StatusBadRequest
	}

	key := tierVal + modelVal

	i.Mutex.Lock()
	defer i.Mutex.Unlock()

	if i.ModelRateLimitCache == nil {
		i.ModelRateLimitCache = make(map[string]*ModelRateLimit)
	}

	if _, exists := i.ModelRateLimitCache[key]; exists {
		log.Printf("[InternalModelRateLimitCache.Add] error: conflict, rate limit entry already exists (key=%s, model=%s, tier=%s)", key, modelVal, tierVal)
		return http.StatusConflict
	}

	m.Mutex.Lock()
	respClassificationTextOnlyPerMessage := int64(math.Floor(float64(*d.RTpm/105))) - max(int64(int64(math.Floor(float64(*d.RTpm/105)))*5/100), 1)
	respAnswer := int64(math.Floor(float64(*d.RTpm/150))) - max(int64(int64(math.Floor(float64(*d.RTpm/150)))*5/100), 1)
	respContact := int64(math.Floor(float64(*d.RTpm/50))) - max(int64(int64(math.Floor(float64(*d.RTpm/50)))*5/100), 1)
	m.Rpm = d.Rpm
	m.Rpd = d.Rpd
	m.Tpm = d.Tpm
	m.Delete = i.DeleteModelRateLimit
	m.RespClassificationTextOnlyPerMessage = &respClassificationTextOnlyPerMessage
	m.RespAnswer = &respAnswer
	m.RespContactClassificationPerMesage = &respContact
	m.Mutex.Unlock()

	i.ModelRateLimitCache[key] = m
	return http.StatusOK
}

func (i *InternalModelRateLimitCache) GetData(model, tier string) (*ModelRateLimit, int) {
	if i == nil {
		log.Printf("[InternalModelRateLimitCache.GetData] error: cache receiver is nil (model=%q, tier=%q)", model, tier)
		return nil, http.StatusBadRequest
	}

	modelVal := strings.TrimSpace(model)
	tierVal := strings.TrimSpace(tier)
	if modelVal == "" || tierVal == "" {
		log.Printf("[InternalModelRateLimitCache.GetData] error: bad request, empty model or tier (model=%q, tier=%q)", model, tier)
		return nil, http.StatusBadRequest
	}

	if !models_enums.ModelCheck(modelVal) || !models_enums.TierKeyCheck(tierVal) {
		log.Printf("[InternalModelRateLimitCache.GetData] error: bad request, invalid model or tier (model=%q, tier=%q)", modelVal, tierVal)
		return nil, http.StatusBadRequest
	}

	key := tierVal + modelVal

	i.Mutex.RLock()
	defer i.Mutex.RUnlock()

	if i.ModelRateLimitCache == nil {
		log.Printf("[InternalModelRateLimitCache.GetData] error: not found, ModelRateLimitCache map is nil (key=%s)", key)
		return nil, http.StatusNotFound
	}

	entry, exists := i.ModelRateLimitCache[key]
	if !exists || entry == nil {
		log.Printf("[InternalModelRateLimitCache.GetData] error: not found, rate limit entry not in cache (key=%s, model=%s, tier=%s)", key, modelVal, tierVal)
		return nil, http.StatusNotFound
	}

	return entry, http.StatusOK
}

func (i *InternalModelRateLimitCache) WatchDeleteModelRateLimit(ctx context.Context) {
	if i == nil {
		log.Printf("[InternalModelRateLimitCache.WatchDeleteModelRateLimit] error: cache receiver is nil")
		return
	}

	if i.DeleteModelRateLimit == nil {
		log.Printf("[InternalModelRateLimitCache.WatchDeleteModelRateLimit] error: DeleteModelRateLimit channel is nil")
		return
	}

	for {
		select {
		case <-ctx.Done():
			log.Printf("[InternalModelRateLimitCache.WatchDeleteModelRateLimit] info: context cancelled, stopping watcher (reason=%v)", ctx.Err())
			return

		case rawKey, ok := <-i.DeleteModelRateLimit:
			if !ok {
				log.Printf("[InternalModelRateLimitCache.WatchDeleteModelRateLimit] error: DeleteModelRateLimit channel closed unexpectedly")
				return
			}

			key := strings.TrimSpace(rawKey)
			if key == "" {
				log.Printf("[InternalModelRateLimitCache.WatchDeleteModelRateLimit] error: received empty key from DeleteModelRateLimit channel (raw_key=%q)", rawKey)
				continue
			}

			i.Mutex.Lock()
			var entry *ModelRateLimit
			var exists bool
			if i.ModelRateLimitCache != nil {
				entry, exists = i.ModelRateLimitCache[key]
				if exists {
					delete(i.ModelRateLimitCache, key)
				}
			}
			i.Mutex.Unlock()

			if !exists || entry == nil {
				log.Printf("[InternalModelRateLimitCache.WatchDeleteModelRateLimit] error: rate limit entry not found in cache for deletion (key=%s)", key)
				continue
			}

			entry.Mutex.Lock()
			entry.Rpm = nil
			entry.Rpd = nil
			entry.Tpm = nil
			entry.Delete = nil
			entry.Mutex.Unlock()
		}
	}
}
