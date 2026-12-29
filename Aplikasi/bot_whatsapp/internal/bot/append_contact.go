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
		log.Printf("[Bot.AppendTOCContact] SKIP: bot atau contact nil (b_nil=%v contact_nil=%v)", b == nil, contact == nil)
		return
	}

	userID := b.UserId.String()
	jid := "<nil>"
	if contact.WaJid != nil {
		jid = *contact.WaJid
	}
	kind := "<nil>"
	if contact.Kind != nil {
		kind = *contact.Kind
	}
	displayName := "<nil>"
	if contact.DisplayName != nil {
		displayName = *contact.DisplayName
	}

	log.Printf("[Bot.AppendTOCContact] START user_id=%s jid=%s kind=%s display_name=%q", userID, jid, kind, displayName)

	// [1/6] Cache user
	log.Printf("[Bot.AppendTOCContact] [1/6] Mengambil GlobalUsersDataCache user_id=%s jid=%s", userID, jid)
	u, s := cache.GlobalUsersDataCache.GetData(userID)
	if s != http.StatusOK || u == nil {
		log.Printf("[Bot.AppendTOCContact] [1/6] SKIP: gagal ambil cache user user_id=%s jid=%s status=%d u_nil=%v", userID, jid, s, u == nil)
		return
	}
	log.Printf("[Bot.AppendTOCContact] [1/6] OK: cache user ditemukan user_id=%s jid=%s status=%d", userID, jid, s)

	// [2/6] Preference & AI Credential
	log.Printf("[Bot.AppendTOCContact] [2/6] Membaca ModelPreference & AICredential user_id=%s jid=%s", userID, jid)
	pref := u.GetModelPreference()
	cred := u.GetAICredential()
	if pref == nil || cred == nil || cred.Tier == nil {
		log.Printf("[Bot.AppendTOCContact] [2/6] SKIP: pref/cred/tier nil user_id=%s jid=%s pref_nil=%v cred_nil=%v tier_nil=%v", userID, jid, pref == nil, cred == nil, cred == nil || cred.Tier == nil)
		return
	}

	modelName := pref.ContactAnalyze
	if modelName == nil || *modelName == "" {
		log.Printf("[Bot.AppendTOCContact] [2/6] SKIP: model ContactAnalyze kosong user_id=%s jid=%s", userID, jid)
		return
	}
	log.Printf("[Bot.AppendTOCContact] [2/6] OK: model=%s tier=%v user_id=%s jid=%s", *modelName, *cred.Tier, userID, jid)

	// [3/6] Rate Limit
	log.Printf("[Bot.AppendTOCContact] [3/6] Mengambil GlobalModelRateLimitCache user_id=%s jid=%s model=%s tier=%v", userID, jid, *modelName, *cred.Tier)
	dataLimit, status := cache.GlobalModelRateLimitCache.GetData(*modelName, *cred.Tier)
	if status != http.StatusOK || dataLimit == nil {
		log.Printf("[Bot.AppendTOCContact] [3/6] SKIP: gagal ambil rate limit user_id=%s jid=%s model=%s tier=%v status=%d dataLimit_nil=%v", userID, jid, *modelName, *cred.Tier, status, dataLimit == nil)
		return
	}
	log.Printf("[Bot.AppendTOCContact] [3/6] OK: rate limit ditemukan user_id=%s jid=%s status=%d", userID, jid, status)

	// [4/6] Ekstrak maxBatchSize, rpd, maxWait
	var maxBatchSize int64
	var rpd int64

	if res := dataLimit.GetRespContactClassificationPerMessage(); res != nil {
		maxBatchSize = *res
	}
	if res := dataLimit.GetRpd(); res != nil {
		rpd = *res
	}
	log.Printf("[Bot.AppendTOCContact] [4/6] Config rate limit dibaca user_id=%s jid=%s maxBatchSize=%d rpd=%d", userID, jid, maxBatchSize, rpd)

	if maxBatchSize <= 0 || rpd <= 0 {
		log.Printf("[Bot.AppendTOCContact] [4/6] SKIP: maxBatchSize atau rpd <= 0 user_id=%s jid=%s model=%s tier=%v maxBatchSize=%d rpd=%d", userID, jid, *modelName, *cred.Tier, maxBatchSize, rpd)
		return
	}

	perReq := (24 * time.Hour) / time.Duration(rpd)
	maxWait := perReq.Round(time.Second)
	if maxWait < time.Second {
		maxWait = time.Second
	}
	log.Printf("[Bot.AppendTOCContact] [4/6] OK: kalkulasi selesai user_id=%s jid=%s perReq=%s maxWait=%s", userID, jid, perReq, maxWait)

	// [5/6] Masuk ke antrean (mutex)
	contactCopy := *contact
	now := time.Now()
	var pushTOC *QueueTOCContact

	log.Printf("[Bot.AppendTOCContact] [5/6] Menunggu b.Mutex.Lock() user_id=%s jid=%s", userID, jid)
	b.Mutex.Lock()
	log.Printf("[Bot.AppendTOCContact] [5/6] b.Mutex.Lock() didapat user_id=%s jid=%s toc_nil=%v", userID, jid, b.TOCReferenceRN == nil)

	if b.TOCReferenceRN == nil {
		qc := &QueueTOCContact{
			BuffContact:  make([]*pg_models.ChatEntities, 0, maxBatchSize),
			CreatedAt:    now,
			MaxWait:      maxWait,
			MaxBatchSize: maxBatchSize,
		}
		qc.Mutex.Lock()
		qc.BuffContact = append(qc.BuffContact, &contactCopy)
		qcLen := len(qc.BuffContact)
		qc.Mutex.Unlock()

		b.TOCReferenceRN = qc
		pushTOC = qc
		log.Printf("[Bot.AppendTOCContact] [5/6] Queue baru dibuat user_id=%s jid=%s len=%d/%d maxWait=%s created_at=%s", userID, jid, qcLen, maxBatchSize, maxWait, now.Format(time.RFC3339Nano))
	} else {
		current := b.TOCReferenceRN
		current.Mutex.Lock()
		currLenBefore := len(current.BuffContact)
		currMax := current.MaxBatchSize
		full := int64(currLenBefore) >= currMax
		log.Printf("[Bot.AppendTOCContact] [5/6] Cek queue aktif user_id=%s jid=%s len=%d/%d full=%v", userID, jid, currLenBefore, currMax, full)

		if !full {
			current.BuffContact = append(current.BuffContact, &contactCopy)
			currLenAfter := len(current.BuffContact)
			current.Mutex.Unlock()
			log.Printf("[Bot.AppendTOCContact] [5/6] Contact ditambahkan ke queue aktif user_id=%s jid=%s len=%d/%d", userID, jid, currLenAfter, currMax)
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
			nextLen := len(next.BuffContact)
			next.Mutex.Unlock()

			b.TOCReferenceRN = next
			pushTOC = next
			log.Printf("[Bot.AppendTOCContact] [5/6] Queue penuh (%d/%d), rotasi ke queue baru user_id=%s jid=%s len=%d/%d maxWait=%s created_at=%s", currLenBefore, currMax, userID, jid, nextLen, maxBatchSize, maxWait, now.Format(time.RFC3339Nano))
		}
	}
	b.Mutex.Unlock()
	log.Printf("[Bot.AppendTOCContact] [5/6] b.Mutex.Unlock() dilepas user_id=%s jid=%s will_push=%v", userID, jid, pushTOC != nil)

	// [6/6] Push ke channel worker
	if pushTOC != nil {
		if b.ContactOnlyMessage == nil {
			log.Printf("[Bot.AppendTOCContact] [6/6] SKIP push: channel ContactOnlyMessage nil user_id=%s jid=%s dur=%s", userID, jid, time.Since(start))
			return
		}
		log.Printf("[Bot.AppendTOCContact] [6/6] Mengirim queue ke ContactOnlyMessage user_id=%s jid=%s ch_len=%d ch_cap=%d", userID, jid, len(b.ContactOnlyMessage), cap(b.ContactOnlyMessage))
		select {
		case <-ctx.Done():
			log.Printf("[Bot.AppendTOCContact] [6/6] CANCEL push: ctx done user_id=%s jid=%s dur=%s err=%v", userID, jid, time.Since(start), ctx.Err())
		case b.ContactOnlyMessage <- pushTOC:
			log.Printf("[Bot.AppendTOCContact] [6/6] OK push: queue terkirim ke ContactOnlyMessage user_id=%s jid=%s dur=%s", userID, jid, time.Since(start))
		}
		log.Printf("[Bot.AppendTOCContact] END (with push) user_id=%s jid=%s dur=%s", userID, jid, time.Since(start))
		return
	}

	log.Printf("[Bot.AppendTOCContact] END (no push) user_id=%s jid=%s dur=%s", userID, jid, time.Since(start))
}
