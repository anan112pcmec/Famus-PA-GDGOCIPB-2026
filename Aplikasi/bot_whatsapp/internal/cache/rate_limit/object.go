package rate_limit_cache

import (
	"log"
	"math"
	"net/http"
	"strings"
	"sync"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type ModelRateLimit struct {
	Mutex                                     sync.Mutex
	Rpm                                       *int64
	Rpd                                       *int64
	Tpm                                       *int64
	ITpm                                      *int64
	RTpm                                      *int64
	RespClassificationTextOnlyPerMessage      *int64
	RespAnswer                                *int64
	RespClassificationTextWithMediaPerMessage *int64
	RespContactClassificationPerMesage        *int64
	Delete                                    chan<- string
}

func (m *ModelRateLimit) UpdateModelRateLimit(d *pg_models.ModelRateLimit) int {
	if m == nil {
		log.Printf("[ModelRateLimit.Update] error: ModelRateLimit receiver is nil")
		return http.StatusBadRequest
	}

	if d == nil || d.Model == nil || d.Tier == nil {
		log.Printf("[ModelRateLimit.Update] error: bad request, invalid payload or nil Model/Tier (payload=%+v)", d)
		return http.StatusBadRequest
	}

	modelVal := strings.TrimSpace(*d.Model)
	tierVal := strings.TrimSpace(*d.Tier)
	if modelVal == "" || tierVal == "" || !models_enums.ModelCheck(modelVal) || !models_enums.TierKeyCheck(tierVal) {
		log.Printf("[ModelRateLimit.Update] error: bad request, invalid Model or Tier value (model=%q, tier=%q)", *d.Model, *d.Tier)
		return http.StatusBadRequest
	}

	m.Mutex.Lock()
	defer m.Mutex.Unlock()

	if d.Rpm != nil {
		m.Rpm = d.Rpm
	}

	if d.Rpd != nil {
		m.Rpd = d.Rpd
	}

	if d.Tpm != nil {
		m.Tpm = d.Tpm

	}

	if d.RTpm != nil {
		m.RTpm = d.RTpm
		respClassificationTextOnlyPerMessage := int64(math.Floor(float64(*d.RTpm/105))) - max(int64(int64(math.Floor(float64(*d.RTpm/105)))*5/100), 1)
		respAnswer := int64(math.Floor(float64(*d.RTpm/150))) - max(int64(int64(math.Floor(float64(*d.RTpm/150)))*5/100), 1)
		respContact := int64(math.Floor(float64(*d.RTpm/50))) - max(int64(int64(math.Floor(float64(*d.RTpm/50)))*5/100), 1)
		m.RespClassificationTextOnlyPerMessage = &respClassificationTextOnlyPerMessage
		m.RespAnswer = &respAnswer
		m.RespContactClassificationPerMesage = &respContact
	}

	if d.ITpm != nil {
		m.ITpm = d.ITpm
	}

	return http.StatusOK
}

func (m *ModelRateLimit) DeleteModelRateLimit(d *pg_models.ModelRateLimit) int {
	if m == nil {
		log.Printf("[ModelRateLimit.Delete] error: ModelRateLimit receiver is nil ")
		return http.StatusBadRequest
	}

	m.Mutex.Lock()
	m.Rpm = nil
	m.Rpd = nil
	m.Tpm = nil
	delCh := m.Delete
	m.Mutex.Unlock()

	trimmedKey := strings.TrimSpace(*d.Tier + *d.Model)
	if trimmedKey == "" {
		log.Printf("[ModelRateLimit.Delete] error: empty delete key provided")
		return http.StatusBadRequest
	}

	if delCh == nil {
		log.Printf("[ModelRateLimit.Delete] error: Delete channel is nil (key=%q)", trimmedKey)
		return http.StatusInternalServerError
	}

	delCh <- trimmedKey
	return http.StatusOK
}
