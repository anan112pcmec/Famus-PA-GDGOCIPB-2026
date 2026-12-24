package bot

import (
	"context"
	"net/http"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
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
			if evt.Action == nil {
				// Kontak dihapus
				return
			}

			name := strings.TrimSpace(evt.Action.GetFullName())
			if name == "" {
				name = strings.TrimSpace(evt.Action.GetFirstName())
			}
			if name == "" && b.Client.Store != nil && b.Client.Store.Contacts != nil {
				if info, err := b.Client.Store.Contacts.GetContact(ctx, evt.JID); err == nil && info.Found {
					switch {
					case info.FullName != "":
						name = info.FullName
					case info.FirstName != "":
						name = info.FirstName
					case info.PushName != "":
						name = info.PushName
					case info.BusinessName != "":
						name = info.BusinessName
					}
				}
			}

			jidStr := evt.JID.User
			if ce != nil && ce[jidStr] != nil && name != "" {
				displayName := name
				chatEntitiesUpdate := pg_models.ChatEntities{
					WaJid:       &jidStr,
					DisplayName: &displayName,
				}
				d, s := chatEntitiesUpdate.Get(ctx)
				if s != http.StatusOK {
					return
				}

			}

		case *events.Message:
			if protoMsg := evt.Message.GetProtocolMessage(); protoMsg != nil {
				switch protoMsg.GetType() {
				case waE2E.ProtocolMessage_MESSAGE_EDIT:
					m := b.TranslateEventMessage(ctx, evt)
					b.AppendMessage(ctx, &m)
				case waE2E.ProtocolMessage_REVOKE:
					// Pesan dihapus
				}
				return
			}

			m := b.TranslateEventMessage(ctx, evt)
			b.AppendMessage(ctx, &m)
		}
	})

	// 3. Tahan fungsi agar tetap hidup menunggu event sampai ctx dibatalkan
	<-ctx.Done()

	// 4. Bersihkan handler & tutup koneksi saat shutdown
	b.Client.RemoveEventHandler(handlerID)
	b.Client.Disconnect()
}
