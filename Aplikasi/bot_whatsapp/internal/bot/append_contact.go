package bot

import (
	"context"
	"net/http"
	"sync"
	"time"

	"Murot-pa/bot-whatsapp/internal/cache"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type QueueTOCContact struct {
	Mutex        sync.Mutex
	BuffContact  []*pg_models.ChatEntities
	CreatedAt    time.Time
	MaxWait      time.Duration
	MaxBatchSize int64
}

func (b *Bot) AppendTOCContact(ctx context.Context, contact *pg_models.ChatEntities) {
	if b == nil || contact == nil {
		return
	}

	u, s := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if s != http.StatusOK || u == nil {
		return
	}

	pref := u.GetModelPreference()
	cred := u.GetAICredential()
	if pref == nil || cred == nil || cred.Tier == nil {
		return
	}

	modelName := pref.TextAnalyze
	if modelName == nil || *modelName == "" {
		return
	}

	dataLimit, status := cache.GlobalModelRateLimitCache.GetData(*modelName, *cred.Tier)
	if status != http.StatusOK || dataLimit == nil {
		return
	}

	var maxBatchSize int64
	var rpd int64

	if res := dataLimit.GetRespContactClassificationPerMessage(); res != nil {
		maxBatchSize = *res
	}
	if res := dataLimit.GetRpd(); res != nil {
		rpd = *res
	}

	if maxBatchSize <= 0 || rpd <= 0 {
		return
	}

	perReq := (24 * time.Hour) / time.Duration(rpd)
	maxWait := perReq.Round(time.Second)
	if maxWait < time.Second {
		maxWait = time.Second
	}

	contactCopy := *contact
	now := time.Now()
	var pushTOC *QueueTOCContact

	b.Mutex.Lock()
	if b.TOCReferenceRN == nil {
		qc := &QueueTOCContact{
			BuffContact:  make([]*pg_models.ChatEntities, 0, maxBatchSize),
			CreatedAt:    now,
			MaxWait:      maxWait,
			MaxBatchSize: maxBatchSize,
		}
		qc.Mutex.Lock()
		qc.BuffContact = append(qc.BuffContact, &contactCopy)
		qc.Mutex.Unlock()

		b.TOCReferenceRN = qc
		pushTOC = qc
	} else {
		current := b.TOCReferenceRN
		current.Mutex.Lock()
		full := int64(len(current.BuffContact)) >= current.MaxBatchSize
		if !full {
			current.BuffContact = append(current.BuffContact, &contactCopy)
			current.Mutex.Unlock()
		} else {
			current.Mutex.Unlock()

			next := &QueueTOCContact{
				BuffContact:  make([]*pg_models.ChatEntities, 0, maxBatchSize),
				CreatedAt:    now,
				MaxWait:      maxWait,
				MaxBatchSize: maxBatchSize,
			}
			next.Mutex.Lock()
			next.BuffContact = append(next.BuffContact, &contactCopy)
			next.Mutex.Unlock()

			b.TOCReferenceRN = next
			pushTOC = next
		}
	}
	b.Mutex.Unlock()

	if pushTOC != nil && b.ContactOnlyMessage != nil {
		select {
		case <-ctx.Done():
		case b.ContactOnlyMessage <- pushTOC:
		}
	}
}
