package bot

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"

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
			cleanJID := jid.ToNonAD()
			if cleanJID.IsEmpty() || cleanJID.User == "" {
				continue
			}
			if cleanJID.Server != types.DefaultUserServer && cleanJID.Server != types.HiddenUserServer {
				continue
			}

			jidStr := cleanJID.String()
			if _, exists := seen[jidStr]; exists {
				continue
			}

			displayName := info.FullName
			if strings.TrimSpace(displayName) == "" {
				displayName = info.PushName
			}
			if strings.TrimSpace(displayName) == "" {
				displayName = info.BusinessName
			}
			if strings.TrimSpace(displayName) == "" {
				displayName = cleanJID.User
			}

			var nomor *string
			if cleanJID.Server == types.DefaultUserServer {
				nomor = strPtr(cleanJID.User)
			}

			seen[jidStr] = struct{}{}
			result = append(result, pg_models.ChatEntities{
				ID:          uuid.New(),
				UserID:      b.UserId,
				WaJid:       strPtr(jidStr),
				Kind:        strPtr("CONTACT"),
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
		cleanJID := grp.JID.ToNonAD()
		if cleanJID.IsEmpty() || cleanJID.User == "" {
			continue
		}

		jidStr := cleanJID.String()
		if _, exists := seen[jidStr]; exists {
			continue
		}

		kind := "GROUP"
		if grp.IsParent {
			kind = "COMMUNITY"
		}

		name := grp.Name
		if strings.TrimSpace(name) == "" {
			name = cleanJID.User
		}

		seen[jidStr] = struct{}{}
		result = append(result, pg_models.ChatEntities{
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

// Unpair melepas perangkat dan menghapus seluruh data sesinya.
func (b *Bot) Unpair(ctx context.Context) error {
	defer b.clearQueues()

	if b.Client.Store.ID == nil { // belum pernah berhasil pairing
		b.Client.Disconnect()
		return nil
	}

	if err := b.Client.Logout(ctx); err != nil {
		// Gagal lapor ke WhatsApp (misalnya offline): tetap hapus data lokal.
		b.Client.Disconnect()
		if delErr := b.Client.Store.Delete(ctx); delErr != nil {
			return fmt.Errorf("gagal hapus sesi: %w", delErr)
		}
		return fmt.Errorf("sesi lokal terhapus, tapi gagal unpair di server: %w", err)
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

	b.TOMReferenceRN, b.TWMReferenceRN, b.RCReferenceRN = nil, nil, nil

	for {
		select {
		case <-b.TextOnlyMessage:
		case <-b.TextWithMediaMessage:
		case <-b.RespondChat:
		default:
			return
		}
	}
}
