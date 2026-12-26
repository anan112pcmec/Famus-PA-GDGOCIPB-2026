package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"

	"Murot-pa/bot-whatsapp/internal/cache"
	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	"Murot-pa/bot-whatsapp/internal/helper"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) GetAllChatting(ctx context.Context) ([]pg_models.ChatEntities, error) {
	if b == nil || b.Client == nil || b.Client.Store == nil {
		return nil, fmt.Errorf("bot atau whatsmeow client/store belum terinisialisasi")
	}

	result := make([]pg_models.ChatEntities, 0)
	seen := make(map[string]struct{})
	now := time.Now()
	userIDStr := b.UserId.String()

	strPtr := func(s string) *string {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			return nil
		}
		v := trimmed
		return &v
	}

	resolveAwasi := func(jidKey string) *bool {
		awasi := true
		if err := IsExclusionFromJID(userIDStr, jidKey); err != nil {
			awasi = false
		}
		return &awasi
	}

	// 1. Kontak dari store whatsmeow
	if b.Client.Store.Contacts != nil {
		contacts, err := b.Client.Store.Contacts.GetAllContacts(ctx)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil daftar kontak: %w", err)
		}

		for jid, info := range contacts {
			kind, jidStr, err := ResolveJID(ctx, b.Client, jid)
			if err != nil {
				continue
			}

			if _, exists := seen[jidStr]; exists {
				continue
			}

			userPart, serverPart, _ := strings.Cut(jidStr, "@")

			displayName := info.FullName
			if strings.TrimSpace(displayName) == "" {
				displayName = info.PushName
			}
			if strings.TrimSpace(displayName) == "" {
				displayName = info.BusinessName
			}
			if strings.TrimSpace(displayName) == "" {
				displayName = userPart
			}

			var nomor *string
			if serverPart == types.DefaultUserServer {
				nomor = strPtr(userPart)
			}

			seen[jidStr] = struct{}{}
			result = append(result, pg_models.ChatEntities{
				ID:          uuid.New(),
				UserID:      b.UserId,
				WaJid:       strPtr(jidStr),
				Kind:        strPtr(kind),
				DisplayName: strPtr(displayName),
				Nomor:       nomor,
				Awasi:       resolveAwasi(jidStr),
				CreatedAt:   &now,
				UpdatedAt:   &now,
			})
		}
	}

	// 2. Grup & Komunitas yang diikuti
	groups, err := b.Client.GetJoinedGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar grup/komunitas: %w", err)
	}

	for _, grp := range groups {
		if grp == nil {
			continue
		}

		kind, jidStr, err := ResolveJID(ctx, b.Client, grp.JID)
		if err != nil {
			continue
		}

		if _, exists := seen[jidStr]; exists {
			continue
		}

		userPart, _, _ := strings.Cut(jidStr, "@")

		if grp.IsParent {
			kind = models_enums.KindCommunity
		}

		name := grp.Name
		if strings.TrimSpace(name) == "" {
			name = userPart
		}

		seen[jidStr] = struct{}{}
		result = append(result, pg_models.ChatEntities{
			ID:          uuid.New(),
			UserID:      b.UserId,
			WaJid:       strPtr(jidStr),
			Kind:        strPtr(kind),
			DisplayName: strPtr(name),
			Awasi:       resolveAwasi(jidStr),
			CreatedAt:   &now,
			UpdatedAt:   &now,
		})
	}

	return result, nil
}

func (b *Bot) ExecuteAllScheduledChat(ctx context.Context) {
	if b == nil || ctx == nil {
		return
	}

	u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK || u == nil {
		return
	}

	scs := u.GetScheduledChats()
	today := time.Now().Weekday()

	for _, sc := range scs {
		if sc == nil || sc.Hari == nil {
			continue
		}

		hariIni := false
		for _, hari := range *sc.Hari {
			if helper.MatchHari(hari, today) {
				hariIni = true
				break
			}
		}

		if !hariIni {
			continue
		}

		go func(konteks context.Context, datasc *pg_models.ScheduledChat, bot *Bot) {
			if bot == nil || datasc == nil || datasc.TargetJID == nil || datasc.MessageText == nil {
				return
			}

			wait := time.Until(*datasc.ScheduledAt) // sesuaikan jika ScheduledAt bertipe *time.Time atau method
			if wait < 0 {
				return // atau kirim langsung kalau memang boleh terlambat
			}

			timer := time.NewTimer(wait)
			defer timer.Stop()

			select {
			case <-konteks.Done():
				return
			case <-timer.C:
				bot.SendMessageTo(*datasc.TargetJID, *datasc.MessageText)
			}
		}(ctx, sc, b)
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

func (b *Bot) AskContactRelationLike(d []*pg_models.ChatEntities)

// clearQueues membuang pesan yang masih antre di memori.
func (b *Bot) clearQueues() {
	b.Mutex.Lock()
	defer b.Mutex.Unlock()

	b.TOMReferenceRN, b.TWMReferenceRN, b.RCReferenceRN, b.TOCReferenceRN = nil, nil, nil, nil

	for {
		select {
		case <-b.TextOnlyMessage:
		case <-b.TextWithMediaMessage:
		case <-b.RespondChat:
		case <-b.ContactOnlyMessage:
		default:
			return
		}
	}
}

func (b *Bot) ConsumeSendMessage(ctx context.Context) {
	u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK {
		return
	}

	channel := u.PassSendMessageChannel()

	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-channel:
			if !ok {
				return
			}
			if msg == nil {
				continue
			}

			if msg.TargetJID == nil || msg.MessageText == nil {
				continue
			}

			b.SendMessageTo(*msg.TargetJID, *msg.MessageText)

			log.Printf("SendMessage: %+v\n", msg)
		}
	}
}

func (b *Bot) ConsumeScheduledChats(ctx context.Context) {

	u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK {
		return
	}

	channel := u.PassNewScheduledChatChannel()

	for {
		select {
		case <-ctx.Done():
			return
		case chatID, ok := <-channel:
			if !ok {
				continue
			}
			if chatID == "" {
				continue
			}

			nu, nstatus := cache.GlobalUsersDataCache.GetData(b.UserId.String())
			if nstatus != http.StatusOK {
				continue
			}
			nsc := nu.GetScheduledChats()

			today := time.Now().Weekday()

			hariIni := false
			for _, hari := range *nsc[chatID].Hari {
				if helper.MatchHari(hari, today) {
					hariIni = true
					break
				}
			}

			if !hariIni {
				continue
			}

			go func(konteks context.Context, datasc *pg_models.ScheduledChat, bot *Bot) {
				if bot == nil || datasc == nil || datasc.TargetJID == nil || datasc.MessageText == nil {
					return
				}

				wait := time.Until(*datasc.ScheduledAt) // sesuaikan jika ScheduledAt bertipe *time.Time atau method
				if wait < 0 {
					return // atau kirim langsung kalau memang boleh terlambat
				}

				timer := time.NewTimer(wait)
				defer timer.Stop()

				select {
				case <-konteks.Done():
					return
				case <-timer.C:
					bot.SendMessageTo(*datasc.TargetJID, *datasc.MessageText)
				}
			}(ctx, nsc[chatID], b)

			log.Printf("Scheduled chat: %s\n", chatID)
		}
	}
}

func (b *Bot) ConsumePhoneNumberChanged(ctx context.Context) {
	if ctx == nil {
		return
	}

	u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK {
		return
	}

	channel := u.PassNewScheduledChatChannel()

	for {
		select {
		case <-ctx.Done():
			return
		case phone, ok := <-channel:
			if !ok {
				return
			}
			phone = strings.TrimSpace(phone)
			if phone == "" {
				continue
			}

			b.Repair(ctx, phone)

			log.Printf("Phone number changed: %s\n", phone)
		}
	}
}
