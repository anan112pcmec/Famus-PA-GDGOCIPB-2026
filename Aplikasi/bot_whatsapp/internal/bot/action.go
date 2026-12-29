package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"

	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/helper"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) GetAllChatting(ctx context.Context) ([]pg_models.ChatEntities, error) {
	start := time.Now()
	if b == nil || b.Client == nil || b.Client.Store == nil {
		log.Printf("[Bot.GetAllChatting] FAIL: bot/client/store nil (b_nil=%v client_nil=%v store_nil=%v)", b == nil, b == nil || b.Client == nil, b == nil || b.Client == nil || b.Client.Store == nil)
		return nil, fmt.Errorf("bot atau whatsmeow client/store belum terinisialisasi")
	}

	userIDStr := b.UserId.String()
	log.Printf("[Bot.GetAllChatting] START user_id=%s", userIDStr)

	result := make([]pg_models.ChatEntities, 0)
	seen := make(map[string]struct{})
	now := time.Now()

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
	if b.Client.Store.Contacts == nil {
		log.Printf("[Bot.GetAllChatting] [1/2] SKIP: Store.Contacts nil user_id=%s", userIDStr)
	} else {
		log.Printf("[Bot.GetAllChatting] [1/2] Mengambil daftar kontak dari store user_id=%s", userIDStr)
		contacts, err := b.Client.Store.Contacts.GetAllContacts(ctx)
		if err != nil {
			log.Printf("[Bot.GetAllChatting] [1/2] FAIL: GetAllContacts error user_id=%s err=%v", userIDStr, err)
			return nil, fmt.Errorf("gagal mengambil daftar kontak: %w", err)
		}
		log.Printf("[Bot.GetAllChatting] [1/2] GetAllContacts awal user_id=%s raw=%d", userIDStr, len(contacts))

		log.Printf("[Bot.GetAllChatting] [1/2] Store kontak kosong, menjalankan FetchAppState WAPatchCriticalUnblockLow user_id=%s", userIDStr)
		syncCtx, cancelSync := context.WithTimeout(ctx, 30*time.Second)
		if err := b.Client.FetchAppState(syncCtx, appstate.WAPatchCriticalUnblockLow, true, false); err != nil {
			log.Printf("[Bot.GetAllChatting] [1/2] FAIL: FetchAppState gagal user_id=%s err=%v", userIDStr, err)
		} else {
			log.Printf("[Bot.GetAllChatting] [1/2] OK: FetchAppState selesai user_id=%s", userIDStr)
			contacts, err = b.Client.Store.Contacts.GetAllContacts(ctx)
			if err != nil {
				cancelSync()
				log.Printf("[Bot.GetAllChatting] [1/2] FAIL: GetAllContacts ulang error user_id=%s err=%v", userIDStr, err)
				return nil, fmt.Errorf("gagal mengambil ulang daftar kontak: %w", err)
			}
			log.Printf("[Bot.GetAllChatting] [1/2] GetAllContacts setelah sync user_id=%s raw=%d", userIDStr, len(contacts))
		}
		cancelSync()

		contactAdded := 0
		contactSkipResolve := 0
		contactSkipDup := 0

		for jid, info := range contacts {
			kind, jidStr, err := ResolveJID(jid, false)
			if err != nil {
				contactSkipResolve++
				log.Printf("[Bot.GetAllChatting] [1/2] SKIP: ResolveJID kontak gagal user_id=%s jid=%s err=%v", userIDStr, jid.String(), err)
				continue
			}

			if _, exists := seen[jidStr]; exists {
				contactSkipDup++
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
			contactAdded++
		}
		log.Printf("[Bot.GetAllChatting] [1/2] OK: kontak diproses user_id=%s raw=%d added=%d skip_resolve=%d skip_dup=%d", userIDStr, len(contacts), contactAdded, contactSkipResolve, contactSkipDup)
	}

	// 2. Grup & Komunitas yang diikuti
	log.Printf("[Bot.GetAllChatting] [2/2] Mengambil daftar grup/komunitas user_id=%s", userIDStr)
	grpCtx, cancelGrp := context.WithTimeout(ctx, 15*time.Second)
	groups, err := b.Client.GetJoinedGroups(grpCtx)
	cancelGrp()
	if err != nil {
		log.Printf("[Bot.GetAllChatting] [2/2] FAIL: GetJoinedGroups error user_id=%s dur=%s err=%v", userIDStr, time.Since(start), err)
		return nil, fmt.Errorf("gagal mengambil daftar grup/komunitas: %w", err)
	}
	log.Printf("[Bot.GetAllChatting] [2/2] GetJoinedGroups return user_id=%s raw=%d dur=%s", userIDStr, len(groups), time.Since(start))

	groupAdded := 0
	groupSkipNil := 0
	groupSkipResolve := 0
	groupSkipDup := 0

	for _, grp := range groups {
		if grp == nil {
			groupSkipNil++
			continue
		}

		kind, jidStr, err := ResolveJID(grp.JID, grp.IsParent)
		if err != nil {
			groupSkipResolve++
			log.Printf("[Bot.GetAllChatting] [2/2] SKIP: ResolveJID grup gagal user_id=%s jid=%s err=%v", userIDStr, grp.JID.String(), err)
			continue
		}

		if _, exists := seen[jidStr]; exists {
			groupSkipDup++
			continue
		}

		userPart, _, _ := strings.Cut(jidStr, "@")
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
		groupAdded++
	}

	log.Printf("[Bot.GetAllChatting] [2/2] OK: grup/komunitas diproses user_id=%s raw=%d added=%d skip_nil=%d skip_resolve=%d skip_dup=%d", userIDStr, len(groups), groupAdded, groupSkipNil, groupSkipResolve, groupSkipDup)
	log.Printf("[Bot.GetAllChatting] END OK user_id=%s total=%d dur=%s", userIDStr, len(result), time.Since(start))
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

	if len(scs) == 0 {
		return
	}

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

			u, sts := cache.GlobalUsersDataCache.GetData(bot.UserId.String())
			if sts == http.StatusOK {
				u.DeleteScheduledChat(datasc)
			}

			select {
			case <-konteks.Done():
				fmt.Println("Penjadwalan Scheduled Chat DIbatalkan")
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
	if b == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}

	u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK || u == nil {
		return
	}

	channel := u.PassSendMessageChannel()
	if channel == nil {
		return
	}

	// Ambil koneksi lewat getter tiap kali akan mengirim event
	// agar reconnect dari actionCheckStatus langsung terpakai.
	notifyWS := func(event any) {
		ws := u.GetWebSocketConnection()
		if ws == nil {
			log.Printf("[Bot.ConsumeSendMessage] warn: koneksi websocket nil, event status pesan dilewati (user_id=%s)", b.UserId)
			return
		}
		if err := ws.WriteJSON(event); err != nil {
			log.Printf("[Bot.ConsumeSendMessage] warn: gagal mengirim event status pesan ke websocket (user_id=%s, err=%v)", b.UserId, err)
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-channel:
			if !ok {
				return
			}
			if msg == nil {
				log.Printf("[Bot.ConsumeSendMessage] warn: menerima pesan nil (user_id=%s)", b.UserId)
				notifyWS(websocket_event.NewSendMessageStatusEvent(websocket_event.Failed))
				continue
			}

			if msg.TargetJID == nil || msg.MessageText == nil ||
				strings.TrimSpace(*msg.TargetJID) == "" || strings.TrimSpace(*msg.MessageText) == "" {
				log.Printf("[Bot.ConsumeSendMessage] error: target JID atau isi pesan kosong (id=%s, user_id=%s)", msg.ID, b.UserId)
				notifyWS(websocket_event.NewSendMessageStatusEvent(websocket_event.Failed))
				continue
			}

			targetJID := strings.TrimSpace(*msg.TargetJID)
			messageText := *msg.MessageText

			if err := b.SendMessageTo(targetJID, messageText); err != nil {
				log.Printf("[Bot.ConsumeSendMessage] error: gagal mengirim pesan (id=%s, target=%s, user_id=%s, err=%v)", msg.ID, targetJID, b.UserId, err)
				notifyWS(websocket_event.NewSendMessageStatusEvent(websocket_event.Failed))
				continue
			}

			notifyWS(websocket_event.NewSendMessageStatusEvent(websocket_event.Success))
			log.Printf("[Bot.ConsumeSendMessage] success (id=%s, target=%s, user_id=%s)", msg.ID, targetJID, b.UserId)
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

				u, sts := cache.GlobalUsersDataCache.GetData(bot.UserId.String())
				if sts == http.StatusOK {
					u.DeleteScheduledChat(datasc)
				}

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

			du, sdu := cache.GlobalUsersDataCache.GetData(b.UserId.String())
			if sdu != http.StatusOK {
				fmt.Println("Gagal mengambil data user terbaru untuk repair")
				continue
			}

			koneksi := du.GetWebSocketConnection()

			b.Repair(ctx, phone, koneksi)

			log.Printf("Phone number changed: %s\n", phone)
		}
	}
}
