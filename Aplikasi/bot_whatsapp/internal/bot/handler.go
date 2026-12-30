package bot

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"Murot-pa/bot-whatsapp/internal/cache"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) Handler(ctx context.Context) {
	if b.Client == nil {
		return
	}

	// 1. Pastikan client terhubung (jika belum terkoneksi)
	if !b.Client.IsConnected() {
		if err := b.Client.Connect(); err != nil {
			// Log error koneksi jika perlu
		}
	}

	// 2. Daftarkan event handler
	handlerID := b.Client.AddEventHandler(func(rawEvt any) {
		// Cegah panic jika event masuk saat ctx sudah dibatalkan
		if ctx.Err() != nil {
			return
		}

		switch evt := rawEvt.(type) {
		case *events.Disconnected:
			// Opsional: coba reconnect jika terputus dan ctx masih aktif
			if ctx.Err() == nil && !b.Client.IsLoggedIn() {
				return
			}
			if ctx.Err() == nil && !b.Client.IsConnected() {
				_ = b.Client.Connect()
			}

		case *events.Presence:
			b.Mutex.Lock()
			b.IsUserOnline = !evt.Unavailable
			b.Mutex.Unlock()

		case *events.Contact:
			u, s := cache.GlobalUsersDataCache.GetData(b.UserId.String())
			if s != http.StatusOK || u == nil {
				return
			}

			ce := u.GetChatEntities()
			jidStr := evt.JID.User
			if jidStr == "" {
				return
			}

			// Format WaJid lengkap agar tidak ambigu antar server
			waJid := evt.JID.ToNonAD().String()
			now := time.Now()

			// Helper kecil untuk mengambil nomor jika JID berbasis nomor (@s.whatsapp.net)
			var nomorPtr *string
			if evt.JID.Server == types.DefaultUserServer && jidStr != "" {
				nomorVal := jidStr
				nomorPtr = &nomorVal
			}

			// ==========================================
			// 1. KONTAK DIHAPUS
			// ==========================================
			if evt.Action == nil {
				if ce == nil || ce[jidStr] == nil {
					return
				}

				// COMMAND: Hapus data ChatEntities di DB
				deleteChatEntities := pg_models.ChatEntities{
					ID:     ce[jidStr].ID,
					UserID: b.UserId,
					WaJid:  ce[jidStr].WaJid,
				}
				if deleteChatEntities.Delete(ctx) != http.StatusOK {
					fmt.Println("[CONTACT][DELETE] Gagal menghapus data ChatEntities di database")
					return
				}

				// COMMAND: Hapus data ChatEntities di Cache
				if u.DeleteChatEntities(&deleteChatEntities) != http.StatusOK {
					fmt.Println("[CONTACT][DELETE] Gagal menghapus data ChatEntities di cache")
					return
				}

				fmt.Println("[CONTACT][DELETE] Berhasil menghapus kontak:", waJid)
				return
			}

			// Ambil nama kontak (FullName -> FirstName -> Store Contacts)
			name := strings.TrimSpace(evt.Action.GetFullName())
			if name == "" {
				name = strings.TrimSpace(evt.Action.GetFirstName())
			}
			if name == "" && b.Client != nil && b.Client.Store != nil && b.Client.Store.Contacts != nil {
				if info, err := b.Client.Store.Contacts.GetContact(ctx, evt.JID); err == nil && info.Found {
					switch {
					case strings.TrimSpace(info.FullName) != "":
						name = strings.TrimSpace(info.FullName)
					case strings.TrimSpace(info.FirstName) != "":
						name = strings.TrimSpace(info.FirstName)
					case strings.TrimSpace(info.PushName) != "":
						name = strings.TrimSpace(info.PushName)
					case strings.TrimSpace(info.BusinessName) != "":
						name = strings.TrimSpace(info.BusinessName)
					}
				}
			}

			displayName := name
			kind := "FRIEND"
			awasiDefault := true

			// ==========================================
			// 2. KONTAK DITAMBAH (belum ada di ChatEntities)
			// ==========================================
			if ce == nil || ce[jidStr] == nil {
				newEntity := pg_models.ChatEntities{
					UserID:      b.UserId,
					WaJid:       &waJid,
					Kind:        &kind,
					DisplayName: &displayName,
					Nomor:       nomorPtr,
					Awasi:       &awasiDefault,
					CreatedAt:   &now,
					UpdatedAt:   &now,
				}

				b.AppendTOCContact(ctx, &newEntity)

				return
			}

			// ==========================================
			// 3. KONTAK DIEDIT (sudah ada di ChatEntities)
			// ==========================================
			existing := ce[jidStr]
			if existing.DisplayName != nil && *existing.DisplayName == displayName {
				// Nama tidak berubah, tidak perlu update DB
				return
			}

			UpdatedEntity := pg_models.ChatEntities{
				ID:          ce[jidStr].ID,
				UserID:      b.UserId,
				WaJid:       &waJid,
				Kind:        &kind,
				DisplayName: &displayName,
				Nomor:       nomorPtr,
				Awasi:       &awasiDefault,
				CreatedAt:   &now,
				UpdatedAt:   &now,
			}

			if UpdatedEntity.Patch(ctx) != http.StatusOK {
				fmt.Println("Gagal update data Contact [CONTACT][EDIT] Nama kontak diupdate:", waJid, "->", displayName)
			}

			fmt.Println("Berhasil [CONTACT][EDIT] Nama kontak diupdate:", waJid, "->", displayName)

			return

		case *events.Message:

			var (
				chatJid, senderJid string
			)

			message := b.TranslateEventMessage(ctx, evt)
			if message.ChatJID != nil {
				chatJid = *message.ChatJID
			}

			if message.SenderJID != nil {
				senderJid = *message.SenderJID
			}

			if errc, errs := IsExclusionFromJID(b.UserId.String(), chatJid), IsExclusionFromJID(b.UserId.String(), senderJid); errc != nil || errs != nil {
				return
			}

			if protoMsg := evt.Message.GetProtocolMessage(); protoMsg != nil {
				switch protoMsg.GetType() {
				case waE2E.ProtocolMessage_MESSAGE_EDIT:
					editedRn := time.Now().String()
					message.EditedAt = &editedRn
					b.AppendMessage(ctx, &message)
				case waE2E.ProtocolMessage_REVOKE:
					b.GetDeleteMessage(ctx, &message)
				}
				return
			}

			b.AppendMessage(ctx, &message)
		}
	})

	// 3. Tahan fungsi agar tetap hidup menunggu event sampai ctx dibatalkan
	<-ctx.Done()

	// 4. Bersihkan handler & tutup koneksi saat shutdown
	b.Client.RemoveEventHandler(handlerID)
}
