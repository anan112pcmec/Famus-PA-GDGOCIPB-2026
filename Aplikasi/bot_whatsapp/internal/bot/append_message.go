package bot

import (
	"context"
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

	hasMedia := message.HasMedia != nil && *message.HasMedia
	if hasMedia {
		b.AppendTWMMessage(ctx, message)
		b.AppendRespondChat(ctx, message)
		return
	}

	b.AppendTOMMessage(ctx, message)
	b.AppendRespondChat(ctx, message)
}

func (b *Bot) AppendTOMMessage(ctx context.Context, message *ms_models.Message) {
	if b == nil || message == nil {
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

	dataLimit.Mutex.Lock()
	if dataLimit.RespClassificationTextOnlyPerMessage != nil {
		maxBatchSize = *dataLimit.RespClassificationTextOnlyPerMessage
	}
	if dataLimit.Rpd != nil {
		rpd = *dataLimit.Rpd
	}
	dataLimit.Mutex.Unlock()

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
		case b.TextOnlyMessage <- pushTOM:
		}
	}
}

func (b *Bot) AppendRespondChat(ctx context.Context, message *ms_models.Message) {
	if b == nil || message == nil {
		return
	}

	ud, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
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
		return
	}

	var maxBatchSize int64
	var rpd int64

	dataLimit.Mutex.Lock()
	if dataLimit.RespAnswer != nil {
		maxBatchSize = *dataLimit.RespAnswer
	}
	if dataLimit.Rpd != nil {
		rpd = *dataLimit.Rpd
	}
	dataLimit.Mutex.Unlock()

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
		case b.RespondChat <- pushRC:
		}
	}
}

func (b *Bot) AppendTWMMessage(ctx context.Context, message *ms_models.Message) {
	if b == nil || message == nil {
		return
	}

	u, s := cache.GlobalUsersDataCache.GetData(b.UserId.String())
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

	dataLimit.Mutex.Lock()
	if dataLimit.Rpd != nil {
		rpd = *dataLimit.Rpd
	}
	if dataLimit.ITpm != nil {
		itpm = *dataLimit.ITpm
	}
	dataLimit.Mutex.Unlock()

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
	tok, err := CountToken(key, *modelName, *media.MimeType, media.BufferMedia)
	if err != nil {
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
		case b.TextWithMediaMessage <- pushTWM:
		}
	}
}
