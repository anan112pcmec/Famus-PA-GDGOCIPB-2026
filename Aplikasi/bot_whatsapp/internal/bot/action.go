package bot

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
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
