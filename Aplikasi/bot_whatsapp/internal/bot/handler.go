package bot

import (
	"context"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

)

func (b *Bot) Handler(ctx context.Context) {
	b.Client.AddEventHandler(func(rawEvt any) {
		switch evt := rawEvt.(type) {
		case *events.Presence:
			// Online jika !evt.Unavailable, offline/unavailable jika evt.Unavailable == true
			if evt.Unavailable {
				// Pengguna offline / last seen (evt.From, evt.LastSeen)
			} else {
				// Pengguna online (evt.From)
			}

		case *events.Contact:
			// evt.Action == nil berarti kontak dihapus; selain itu kontak ditambah/diubah (evt.JID, evt.Action)
			if evt.Action == nil {
				// Kontak dihapus
			} else {
				// Kontak ditambah / diperbarui
			}

		case *events.Message:
			if protoMsg := evt.Message.GetProtocolMessage(); protoMsg != nil {
				switch protoMsg.GetType() {
				case waE2E.ProtocolMessage_MESSAGE_EDIT:
					m := b.TranslateEventMessage(ctx, evt)
					b.AppendMessage(ctx, &m)
					// Pesan diedit
				case waE2E.ProtocolMessage_REVOKE:
					// Pesan dihapus
				}
				return
			}
			// Pesan Baru
			m := b.TranslateEventMessage(ctx, evt)
			b.AppendMessage(ctx, &m)
		}
	})
}