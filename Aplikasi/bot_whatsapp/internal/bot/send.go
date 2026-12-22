package bot

import (
	"context"
	"net/http"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"

	"Murot-pa/bot-whatsapp/internal/enums"
)

func errNotConnected() error {
	return enums.NewError(http.StatusConflict, "bot_tidak_tersambung", "bot belum tersambung ke WhatsApp")
}

// sendText mengirim teks ke JID dan menandainya sebagai balasan bot.
func (b *Bot) sendText(ctx context.Context, targetJID, text string) (string, error) {
	if !b.Paired() || b.wa == nil || !b.wa.IsConnected() {
		return "", errNotConnected()
	}
	jid, err := types.ParseJID(targetJID)
	if err != nil || jid.User == "" {
		return "", enums.NewError(http.StatusBadRequest, "request_salah", "target_jid tidak valid")
	}
	res, err := b.wa.SendMessage(ctx, jid, &waE2E.Message{Conversation: proto.String(text)})
	if err != nil {
		return "", enums.NewError(http.StatusBadGateway, "kirim_gagal", "pesan gagal dikirim")
	}
	b.markBotSent(res.ID)
	return res.ID, nil
}

// Send mengirim teks dengan idempotency draft_id (Human-in-the-Loop / kirim seketika).
// Hanya dipanggil lewat Manager.Do (di goroutine bot).
func (b *Bot) Send(ctx context.Context, draftID, targetJID, text string) (string, error) {
	if id, ok := b.sent[draftID]; ok {
		return id, nil
	}
	id, err := b.sendText(ctx, targetJID, text)
	if err != nil {
		return "", err
	}
	b.sent[draftID] = id
	return id, nil
}

// UnsafeRealtime true kalau user memakai mode unsafe_realtime_monitoring.
func (b *Bot) UnsafeRealtime() bool { return b.unsafeMode() }
