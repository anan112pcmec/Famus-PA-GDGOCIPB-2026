package bot

import (
	"context"
	"log"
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
	start := time.Now()
	if b == nil || contact == nil {
		return
	}

	userID := b.UserId.String()
	jid := "<nil>"
	if contact.WaJid != nil {
		jid = *contact.WaJid
	}

	// [1/6] Cache user
	u, s := cache.GlobalUsersDataCache.GetData(userID)
	if s != http.StatusOK || u == nil {
		return
	}

	// [2/6] Preference & AI Credential
	pref := u.GetModelPreference()
	cred := u.GetAICredential()
	if pref == nil || cred == nil || cred.Tier == nil {
		return
	}

	modelName := pref.ContactAnalyze
	if modelName == nil || *modelName == "" {
		return
	}

	// [3/6] Rate Limit
	dataLimit, status := cache.GlobalModelRateLimitCache.GetData(*modelName, *cred.Tier)
	if status != http.StatusOK || dataLimit == nil {
		return
	}

	// [4/6] Ekstrak maxBatchSize, rpd, maxWait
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

	// [5/6] Masuk ke antrean (mutex)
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
		currLenBefore := len(current.BuffContact)
		currMax := current.MaxBatchSize
		full := int64(currLenBefore) >= currMax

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

	// [6/6] Push ke channel worker
	if pushTOC != nil {
		if b.ContactOnlyMessage == nil {
			log.Printf("[Bot.AppendTOCContact] SKIP push: channel ContactOnlyMessage nil user_id=%s jid=%s dur=%s", userID, jid, time.Since(start))
			return
		}
		select {
		case <-ctx.Done():
			log.Printf("[Bot.AppendTOCContact] CANCEL push: ctx done user_id=%s jid=%s dur=%s err=%v", userID, jid, time.Since(start), ctx.Err())
		case b.ContactOnlyMessage <- pushTOC:
			log.Printf("[Bot.AppendTOCContact] OK push queue user_id=%s jid=%s max_batch=%d max_wait=%s dur=%s", userID, jid, maxBatchSize, maxWait, time.Since(start))
		}
		return
	}
}
