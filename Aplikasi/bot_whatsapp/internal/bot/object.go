package bot

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"

	"Murot-pa/bot-whatsapp/internal/cache"
	config_cache "Murot-pa/bot-whatsapp/internal/cache/config"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
)

type Bot struct {
	Mutex                sync.RWMutex
	UserId               uuid.UUID
	Client               *whatsmeow.Client
	TOMReferenceRN       *QueueMessage
	TextOnlyMessage      chan *QueueMessage
	TWMReferenceRN       *QueueMessage
	TextWithMediaMessage chan *QueueMessage
	RCReferenceRN        *QueueMessage
	RespondChat          chan *QueueMessage
}

func (b *Bot) AppendMessage(ctx context.Context, message ms_models.Message) {
	u, s := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if s != http.StatusOK || u == nil || u.ModelPreference == nil || u.AICredential == nil || u.AICredential.Tier == nil {
		return
	}

	hasMedia := message.HasMedia != nil && *message.HasMedia

	var modelName *string
	if hasMedia {
		modelName = u.ModelPreference.MediaAnalyze
	} else {
		modelName = u.ModelPreference.TextAnalyze
	}
	if modelName == nil || *modelName == "" {
		return
	}

	dataLimit, status := cache.GlobalModelRateLimitCache.GetData(*modelName, *u.AICredential.Tier)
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

	msgCopy := message
	now := time.Now()
	var pushQM *QueueMessage

	b.Mutex.Lock()
	if hasMedia {
		if b.TWMReferenceRN == nil {
			qm := &QueueMessage{
				BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
				CreatedAt:    now,
				MaxWait:      maxWait,
				MaxBatchSize: maxBatchSize,
			}
			qm.Mutex.Lock()
			qm.BuffMessage = append(qm.BuffMessage, &msgCopy)
			qm.Mutex.Unlock()

			b.TWMReferenceRN = qm
			pushQM = qm
		} else {
			current := b.TWMReferenceRN
			current.Mutex.Lock()
			current.BuffMessage = append(current.BuffMessage, &msgCopy)
			exceeded := int64(len(current.BuffMessage)) > current.MaxBatchSize
			current.Mutex.Unlock()

			if exceeded {
				next := &QueueMessage{
					BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
					CreatedAt:    now,
					MaxWait:      maxWait,
					MaxBatchSize: maxBatchSize,
				}
				next.Mutex.Lock()
				next.BuffMessage = append(next.BuffMessage, &msgCopy)
				next.Mutex.Unlock()

				b.TWMReferenceRN = next
				pushQM = next
			}
		}
	} else {
		if b.TOMReferenceRN == nil {
			qm := &QueueMessage{
				BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
				CreatedAt:    now,
				MaxWait:      maxWait,
				MaxBatchSize: maxBatchSize,
			}
			qm.Mutex.Lock()
			qm.BuffMessage = append(qm.BuffMessage, &msgCopy)
			qm.Mutex.Unlock()

			b.TOMReferenceRN = qm
			pushQM = qm
		} else {
			current := b.TOMReferenceRN
			current.Mutex.Lock()
			current.BuffMessage = append(current.BuffMessage, &msgCopy)
			exceeded := int64(len(current.BuffMessage)) > current.MaxBatchSize
			current.Mutex.Unlock()

			if exceeded {
				next := &QueueMessage{
					BuffMessage:  make([]*ms_models.Message, 0, maxBatchSize),
					CreatedAt:    now,
					MaxWait:      maxWait,
					MaxBatchSize: maxBatchSize,
				}
				next.Mutex.Lock()
				next.BuffMessage = append(next.BuffMessage, &msgCopy)
				next.Mutex.Unlock()

				b.TOMReferenceRN = next
				pushQM = next
			}
		}
	}
	b.Mutex.Unlock()

	if pushQM != nil {
		ch := b.TextOnlyMessage
		if hasMedia {
			ch = b.TextWithMediaMessage
		}
		if ch != nil {
			select {
			case <-ctx.Done():
			case ch <- pushQM:
			}
		}
	}
}

func NewBot(ctx context.Context, UserID uuid.UUID) (*Bot, string, error) {
	if UserID == uuid.Nil {
		return nil, "", fmt.Errorf("invalid user id: nil")
	}

	ud, status := cache.GlobalUsersDataCache.GetData(UserID.String())
	if status != http.StatusOK || ud == nil {
		return nil, "", fmt.Errorf("user data not found in cache (status=%d)", status)
	}

	ud.Mutex.RLock()
	var phonePtr *string
	if ud.Users != nil {
		phonePtr = ud.Users.PhoneNumber
	}
	ud.Mutex.RUnlock()

	if phonePtr == nil || strings.TrimSpace(*phonePtr) == "" {
		return nil, "", fmt.Errorf("phone number is empty")
	}

	phone := strings.TrimSpace(*phonePtr)
	phone = strings.TrimPrefix(phone, "+")
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")

	dbURL := strings.TrimSpace(config_cache.PostgresDBUrl)
	if dbURL == "" {
		return nil, "", fmt.Errorf("postgres db url is empty")
	}

	container, err := sqlstore.New(ctx, "postgres", dbURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create whatsmeow sqlstore container: %w", err)
	}

	if err := container.Upgrade(ctx); err != nil {
		_ = container.Close()
		return nil, "", fmt.Errorf("failed to upgrade whatsmeow sqlstore schema: %w", err)
	}

	deviceStore := container.NewDevice()
	client := whatsmeow.NewClient(deviceStore, nil)

	if err := client.Connect(); err != nil {
		_ = container.Close()
		return nil, "", fmt.Errorf("failed to connect whatsmeow client: %w", err)
	}

	pairingCode, err := client.PairPhone(
		ctx,
		phone,
		true,
		whatsmeow.PairClientChrome,
		"Chrome (Linux)",
	)
	if err != nil {
		client.Disconnect()
		_ = container.Close()
		return nil, "", fmt.Errorf("failed to generate pairing code: %w", err)
	}

	bot := &Bot{
		UserId: UserID,
		Client: client,
	}

	return bot, pairingCode, nil
}
