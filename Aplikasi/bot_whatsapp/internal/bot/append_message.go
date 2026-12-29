package bot

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"Murot-pa/bot-whatsapp/internal/cache"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
)

type QueueTOMMessage struct {
	Mutex        sync.Mutex
	BuffMessage  []*ms_models.Message
	CreatedAt    time.Time
	MaxWait      time.Duration
	MaxBatchSize int64
}

type QueueTWMMessage struct {
	Mutex       sync.Mutex
	BuffMessage []*ms_models.Message
	CreatedAt   time.Time
	MaxWait     time.Duration
	LeftedToken int64
}

func (b *Bot) AppendMessage(ctx context.Context, message *ms_models.Message) {
	if message == nil {
		return
	}

	uid := b.UserId.String()
	message.UserID = &uid

	userID := "<nil>"
	if b != nil {
		userID = b.UserId.String()
	}

	if *message.HasMedia {
		log.Printf("[Bot.AppendMessage] Routing ke AppendTWMMessage user_id=%s has_media=true", userID)
		b.AppendTWMMessage(ctx, message)
		return
	} else {
		log.Printf("[Bot.AppendMessage] Routing ke AppendTOMMessage user_id=%s has_media=false", userID)
		b.AppendTOMMessage(ctx, message)
	}

	if b.IsCanReply() == nil {
		b.AppendRespondChat(ctx, message)
	} else {
		log.Printf("[Bot.AppendMessage] SKIP AppendRespondChat: IsCanReply != nil user_id=%s", userID)
	}
}

func (b *Bot) AppendTOMMessage(ctx context.Context, message *ms_models.Message) {
	if b == nil || message == nil {
		return
	}

	userID := b.UserId.String()
	u, s := cache.GlobalUsersDataCache.GetData(userID)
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
		log.Printf("[Bot.AppendTOMMessage] SKIP: gagal ambil rate limit user_id=%s model=%s tier=%s status=%d limit_nil=%v", userID, *modelName, *cred.Tier, status, dataLimit == nil)
		return
	}

	var maxBatchSize int64
	var rpd int64

	if res := dataLimit.GetRespClassificationTextOnlyPerMessage(); res != nil {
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

	msgCopy := *message
	now := time.Now()
	var pushTOM *QueueTOMMessage

	b.Mutex.Lock()
	if b.TOMReferenceRN == nil {
		qm := &QueueTOMMessage{
			BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
			CreatedAt:    now,
			MaxWait:      maxWait,
			MaxBatchSize: maxBatchSize,
		}
		qm.Mutex.Lock()
		qm.BuffMessage = append(qm.BuffMessage, &msgCopy)
		qm.Mutex.Unlock()

		b.TOMReferenceRN = qm
		pushTOM = qm
	} else {
		current := b.TOMReferenceRN
		current.Mutex.Lock()
		full := int64(len(current.BuffMessage)) >= current.MaxBatchSize
		if !full {
			current.BuffMessage = append(current.BuffMessage, &msgCopy)
			current.Mutex.Unlock()
		} else {
			current.Mutex.Unlock()

			next := &QueueTOMMessage{
				BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
				CreatedAt:    now,
				MaxWait:      maxWait,
				MaxBatchSize: maxBatchSize,
			}
			next.Mutex.Lock()
			next.BuffMessage = append(next.BuffMessage, &msgCopy)
			next.Mutex.Unlock()

			b.TOMReferenceRN = next
			pushTOM = next
		}
	}
	b.Mutex.Unlock()

	if pushTOM != nil && b.TextOnlyMessage != nil {
		select {
		case <-ctx.Done():
			log.Printf("[Bot.AppendTOMMessage] SKIP push queue: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
		case b.TextOnlyMessage <- pushTOM:
			log.Printf("[Bot.AppendTOMMessage] OK push queue ke TextOnlyMessage user_id=%s max_batch=%d max_wait=%s", userID, maxBatchSize, maxWait)
		}
	}
}

func (b *Bot) AppendTWMMessage(ctx context.Context, message *ms_models.Message) {
	if b == nil || message == nil {
		return
	}

	userID := b.UserId.String()
	u, s := cache.GlobalUsersDataCache.GetData(userID)
	if s != http.StatusOK || u == nil {
		return
	}

	pref := u.GetModelPreference()
	cred := u.GetAICredential()
	if pref == nil || cred == nil || cred.Tier == nil || cred.GeminiAPIKeyEnc == nil {
		return
	}

	modelName := pref.MediaAnalyze
	if modelName == nil || *modelName == "" {
		return
	}

	dataLimit, status := cache.GlobalModelRateLimitCache.GetData(*modelName, *cred.Tier)
	if status != http.StatusOK || dataLimit == nil {
		return
	}

	var rpd int64
	var itpm int64

	if res := dataLimit.GetRpd(); res != nil {
		rpd = *res
	}
	if res := dataLimit.GetITpm(); res != nil {
		itpm = *res
	}

	if rpd <= 0 || itpm <= 0 {
		return
	}

	if message.Media == nil || len(*message.Media) == 0 {
		return
	}

	media := &(*message.Media)[0]
	if len(media.BufferMedia) == 0 || media.MimeType == nil || *media.MimeType == "" {
		return
	}

	key := *cred.GeminiAPIKeyEnc
	tokStart := time.Now()
	tok, err := CountToken(key, *modelName, *media.MimeType, media.BufferMedia)
	if err != nil {
		log.Printf("[Bot.AppendTWMMessage] FAIL: CountToken error user_id=%s model=%s mime=%s dur=%s err=%v", userID, *modelName, *media.MimeType, time.Since(tokStart), err)
		return
	}
	mediaTokens := int64(tok)

	perReq := (24 * time.Hour) / time.Duration(rpd)
	maxWait := perReq.Round(time.Second)
	if maxWait < time.Second {
		maxWait = time.Second
	}

	msgCopy := *message
	now := time.Now()
	var pushTWM *QueueTWMMessage

	b.Mutex.Lock()
	if b.TWMReferenceRN == nil {
		if mediaTokens > itpm {
			b.Mutex.Unlock()
			return
		}

		qm := &QueueTWMMessage{
			BuffMessage: make([]*ms_models.Message, 0),
			CreatedAt:   now,
			MaxWait:     maxWait,
			LeftedToken: itpm - mediaTokens,
		}
		qm.Mutex.Lock()
		qm.BuffMessage = append(qm.BuffMessage, &msgCopy)
		qm.Mutex.Unlock()

		b.TWMReferenceRN = qm
		pushTWM = qm
	} else {
		current := b.TWMReferenceRN
		current.Mutex.Lock()
		count := len(current.BuffMessage)
		exceeded := current.LeftedToken <= 0 || mediaTokens > current.LeftedToken
		if !exceeded {
			current.BuffMessage = append(current.BuffMessage, &msgCopy)
			current.LeftedToken -= mediaTokens
			current.Mutex.Unlock()
		} else {
			current.Mutex.Unlock()

			if count == 0 && mediaTokens > itpm {
				b.Mutex.Unlock()
				return
			}

			next := &QueueTWMMessage{
				BuffMessage: make([]*ms_models.Message, 0),
				CreatedAt:   now,
				MaxWait:     maxWait,
				LeftedToken: itpm - mediaTokens,
			}
			next.Mutex.Lock()
			next.BuffMessage = append(next.BuffMessage, &msgCopy)
			next.Mutex.Unlock()

			b.TWMReferenceRN = next
			pushTWM = next
		}
	}
	b.Mutex.Unlock()

	if pushTWM != nil && b.TextWithMediaMessage != nil {
		select {
		case <-ctx.Done():
			log.Printf("[Bot.AppendTWMMessage] SKIP push queue: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
		case b.TextWithMediaMessage <- pushTWM:
			log.Printf("[Bot.AppendTWMMessage] OK push queue ke TextWithMediaMessage user_id=%s media_tokens=%d itpm=%d max_wait=%s", userID, mediaTokens, itpm, maxWait)
		}
	}
}

func (b *Bot) AppendRespondChat(ctx context.Context, message *ms_models.Message) {
	if b == nil || message == nil {
		return
	}

	userID := b.UserId.String()
	ud, status := cache.GlobalUsersDataCache.GetData(userID)
	if status != http.StatusOK || ud == nil {
		return
	}

	s := ud.GetSettings()
	if s == nil {
		return
	}

	b.Mutex.RLock()
	isOnline := b.IsUserOnline
	b.Mutex.RUnlock()

	if isOnline {
		if s.AutoReplyEnabled == nil || !*s.AutoReplyEnabled {
			return
		}
		if s.ReplyWhenOnline == nil || !*s.ReplyWhenOnline {
			return
		}
	} else {
		if s.AutoReplyEnabled == nil || !*s.AutoReplyEnabled {
			return
		}
	}

	pref := ud.GetModelPreference()
	cred := ud.GetAICredential()
	if pref == nil || cred == nil || cred.Tier == nil {
		return
	}

	modelName := pref.RespondChat
	if modelName == nil || *modelName == "" {
		return
	}

	dataLimit, status := cache.GlobalModelRateLimitCache.GetData(*modelName, *cred.Tier)
	if status != http.StatusOK || dataLimit == nil {
		log.Printf("[Bot.AppendRespondChat] SKIP: gagal ambil rate limit user_id=%s model=%s tier=%s status=%d limit_nil=%v", userID, *modelName, *cred.Tier, status, dataLimit == nil)
		return
	}

	var maxBatchSize int64
	var rpd int64

	if res := dataLimit.GetRespAnswer(); res != nil {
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

	msgCopy := *message
	now := time.Now()
	var pushRC *QueueTOMMessage

	b.Mutex.Lock()
	if b.RCReferenceRN == nil {
		qm := &QueueTOMMessage{
			BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
			CreatedAt:    now,
			MaxWait:      maxWait,
			MaxBatchSize: maxBatchSize,
		}
		qm.Mutex.Lock()
		qm.BuffMessage = append(qm.BuffMessage, &msgCopy)
		qm.Mutex.Unlock()

		b.RCReferenceRN = qm
		pushRC = qm
	} else {
		current := b.RCReferenceRN
		current.Mutex.Lock()
		full := int64(len(current.BuffMessage)) >= current.MaxBatchSize
		if !full {
			current.BuffMessage = append(current.BuffMessage, &msgCopy)
			current.Mutex.Unlock()
		} else {
			current.Mutex.Unlock()

			next := &QueueTOMMessage{
				BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
				CreatedAt:    now,
				MaxWait:      maxWait,
				MaxBatchSize: maxBatchSize,
			}
			next.Mutex.Lock()
			next.BuffMessage = append(next.BuffMessage, &msgCopy)
			next.Mutex.Unlock()

			b.RCReferenceRN = next
			pushRC = next
		}
	}
	b.Mutex.Unlock()

	if pushRC != nil && b.RespondChat != nil {
		select {
		case <-ctx.Done():
			log.Printf("[Bot.AppendRespondChat] SKIP push queue: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
		case b.RespondChat <- pushRC:
			log.Printf("[Bot.AppendRespondChat] OK push queue ke RespondChat user_id=%s is_online=%v max_batch=%d max_wait=%s", userID, isOnline, maxBatchSize, maxWait)
		}
	}
}
