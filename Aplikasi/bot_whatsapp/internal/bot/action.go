package bot

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"

	"Murot-pa/bot-whatsapp/internal/cache"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) GetAllUsersContact() {
	contacts, err := b.Client.Store.Contacts.GetAllContacts(context.Background())
	if err != nil {
		fmt.Println("gagal ambil kontak:", err)
		return
	}

	for jid, info := range contacts {
		fmt.Printf("JID: %s | PushName: %s | FullName: %s\n", jid.String(), info.PushName, info.FullName)
	}
}

func (b *Bot) SendMessageTo(jidStr string, text string) error {
	jid, err := types.ParseJID(jidStr)
	if err != nil {
		return fmt.Errorf("JID tidak valid: %w", err)
	}

	msg := &waE2E.Message{
		Conversation: proto.String(text),
	}

	_, err = b.Client.SendMessage(context.Background(), jid, msg)
	if err != nil {
		return fmt.Errorf("gagal kirim pesan: %w", err)
	}
	return nil
}

func (b *Bot) GetAllChatting(ctx context.Context) ([]pg_models.ChatEntities, error) {
	if b == nil || b.Client == nil || b.Client.Store == nil {
		return nil, fmt.Errorf("bot atau whatsmeow client/store belum terinisialisasi")
	}

	result := make([]pg_models.ChatEntities, 0)
	seen := make(map[string]struct{})

	strPtr := func(s string) *string {
		if strings.TrimSpace(s) == "" {
			return nil
		}
		v := s
		return &v
	}

	// 1. Kontak dari store whatsmeow
	if b.Client.Store.Contacts != nil {
		contacts, err := b.Client.Store.Contacts.GetAllContacts(ctx)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil daftar kontak: %w", err)
		}

		for jid, info := range contacts {
			if jid.IsEmpty() {
				continue
			}

			jidStr := jid.String()
			if _, exists := seen[jidStr]; exists {
				continue
			}

			displayName := info.FullName
			if displayName == "" {
				displayName = info.PushName
			}
			if displayName == "" {
				displayName = info.BusinessName
			}
			if displayName == "" {
				displayName = jid.User
			}

			var nomor *string
			if jid.Server == types.DefaultUserServer && jid.User != "" {
				nomor = strPtr(jid.User)
			}

			seen[jidStr] = struct{}{}
			result = append(result, pg_models.ChatEntities{
				UserID:      b.UserId,
				WaJid:       strPtr(jidStr),
				Kind:        strPtr("CONTACT"),
				DisplayName: strPtr(displayName),
				Nomor:       nomor,
			})
		}
	}

	// 2. Grup & Komunitas yang diikuti
	groups, err := b.Client.GetJoinedGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar grup/komunitas: %w", err)
	}

	for _, grp := range groups {
		if grp == nil || grp.JID.IsEmpty() {
			continue
		}

		jidStr := grp.JID.String()
		if _, exists := seen[jidStr]; exists {
			continue
		}

		kind := "GROUP"
		if grp.IsParent {
			kind = "COMMUNITY"
		}

		name := grp.Name
		if name == "" {
			name = grp.JID.User
		}

		seen[jidStr] = struct{}{}
		result = append(result, pg_models.ChatEntities{
			UserID:      b.UserId,
			WaJid:       strPtr(jidStr),
			Kind:        strPtr(kind),
			DisplayName: strPtr(name),
		})
	}

	return result, nil
}

func (b *Bot) AppendMessage(ctx context.Context, message *ms_models.Message) {
	if message == nil {
		return
	}

	hasMedia := message.HasMedia != nil && *message.HasMedia
	if hasMedia {
		b.AppendTWMMessage(ctx, message)
		return
	}

	b.AppendTOMMessage(ctx, message)
}

func (b *Bot) AppendTOMMessage(ctx context.Context, message *ms_models.Message) {
	if message == nil {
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
		current.BuffMessage = append(current.BuffMessage, &msgCopy)
		exceeded := int64(len(current.BuffMessage)) > current.MaxBatchSize
		current.Mutex.Unlock()

		if exceeded {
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
		b.TextOnlyMessage <- pushTOM
	}
}

func (b *Bot) AppendTWMMessage(ctx context.Context, message *ms_models.Message) {
	if message == nil {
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
		// Batch masih kosong (count == 0): kalau media sudah melebihi ITpm, langsung skip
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

			// Kalau di batch sekarang belum ada pesan (count == 0) dan medianya sudah > itpm, skip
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
		b.TextWithMediaMessage <- pushTWM
	}
}

func (b *Bot) GetDeleteMessage(ctx context.Context, message *ms_models.Message) {
	_ = ctx
	if b == nil || message == nil {
		return
	}

	targetID := message.ID
	targetWAID := message.WAMessageID
	if (targetID == nil || *targetID == "") && (targetWAID == nil || *targetWAID == "") {
		return
	}

	matchMsg := func(m *ms_models.Message) bool {
		if m == nil {
			return false
		}
		if targetID != nil && *targetID != "" && m.ID != nil && *m.ID == *targetID {
			return true
		}
		if targetWAID != nil && *targetWAID != "" && m.WAMessageID != nil && *m.WAMessageID == *targetWAID {
			return true
		}
		return false
	}

	found := false

	b.Mutex.Lock()
	twm := b.TWMReferenceRN
	tom := b.TOMReferenceRN
	b.Mutex.Unlock()

	if twm != nil {
		twm.Mutex.Lock()
		for i := 0; i < len(twm.BuffMessage); i++ {
			if matchMsg(twm.BuffMessage[i]) {
				twm.BuffMessage = append(twm.BuffMessage[:i], twm.BuffMessage[i+1:]...)
				found = true
				break
			}
		}
		twm.Mutex.Unlock()
	}

	if !found && tom != nil {
		tom.Mutex.Lock()
		for i := 0; i < len(tom.BuffMessage); i++ {
			if matchMsg(tom.BuffMessage[i]) {
				tom.BuffMessage = append(tom.BuffMessage[:i], tom.BuffMessage[i+1:]...)
				found = true
				break
			}
		}
		tom.Mutex.Unlock()
	}

	if !found {
		if status := message.Delete(ctx); status == http.StatusOK {
			fmt.Println("Berhasil menghapus data pesan di database")
		} else {
			fmt.Println("Data pesan tidak ditemukan ")
		}
	}
}
