package bot

import (
	"context"
	"fmt"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"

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
