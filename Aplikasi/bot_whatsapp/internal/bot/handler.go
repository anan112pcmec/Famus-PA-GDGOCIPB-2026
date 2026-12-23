package bot

import (
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

func (b *Bot) Handler() {
	b.Client.AddEventHandler(func(rawEvt any) {
		switch evt := rawEvt.(type) {
		case *events.Message:
			if protoMsg := evt.Message.GetProtocolMessage(); protoMsg != nil {
				switch protoMsg.GetType() {
				case waE2E.ProtocolMessage_MESSAGE_EDIT:
					// Pesan diedit
				case waE2E.ProtocolMessage_REVOKE:
					// Pesan dihapus
				}
				return
			}

			// Pesan Baru
			b.handleMessage(evt)
		}
	})
}
