package bot

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	"Murot-pa/bot-whatsapp/internal/cache"
	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	"Murot-pa/bot-whatsapp/internal/helper"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func hasQuotedContext(waMsg *waE2E.Message) bool {
	if waMsg == nil {
		return false
	}
	if ext := waMsg.GetExtendedTextMessage(); ext != nil && ext.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if img := waMsg.GetImageMessage(); img != nil && img.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if vid := waMsg.GetVideoMessage(); vid != nil && vid.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if aud := waMsg.GetAudioMessage(); aud != nil && aud.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	if doc := waMsg.GetDocumentMessage(); doc != nil && doc.GetContextInfo().GetStanzaID() != "" {
		return true
	}
	return false
}

func pickExt(mimeType, filename string) string {
	if filename != "" {
		if ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), "."); ext != "" {
			return ext
		}
	}
	if mimeType != "" {
		clean := strings.Split(mimeType, ";")[0]
		if exts, err := mime.ExtensionsByType(clean); err == nil && len(exts) > 0 {
			ext := strings.TrimPrefix(strings.ToLower(exts[0]), ".")
			if ext == "jpe" {
				return "jpg"
			}
			return ext
		}
	}
	return ""
}

func (b *Bot) TranslateEventMessage(ctx context.Context, evt *events.Message) ms_models.Message {
	msg := ms_models.Message{}
	if evt == nil {
		return msg
	}

	// id dan wa_message_id
	if evt.Info.ID != "" {
		id := string(b.UserId.String() + "_" + *proto.String(evt.Info.ID))
		msg.ID = &id
		msg.WAMessageID = proto.String(evt.Info.ID)
	}

	// chat_jid
	chatJIDStr := ""
	if !evt.Info.Chat.IsEmpty() {
		chatJIDStr = evt.Info.Chat.ToNonAD().String()
		msg.ChatJID = proto.String(chatJIDStr)
	}

	// sender_jid & nomor (JID murni tanpa device)
	if !evt.Info.Sender.IsEmpty() {
		senderJID := evt.Info.Sender.ToNonAD()
		msg.SenderJID = proto.String(senderJID.String())
		if senderJID.Server == types.DefaultUserServer && senderJID.User != "" {
			msg.Nomor = proto.String(senderJID.User)
		}
	}

	// sender_name
	senderName := evt.Info.PushName
	if senderName != "" {
		msg.SenderName = proto.String(senderName)
	}

	// chat_name
	chatName := ""
	if chatJIDStr != "" {
		if u, s := cache.GlobalUsersDataCache.GetData(b.UserId.String()); s == http.StatusOK && u != nil {
			if cn, ok := u.ChatEntities[chatJIDStr]; ok && cn != nil && cn.DisplayName != nil {
				chatName = *cn.DisplayName
			}
		}
	}
	if chatName == "" && !evt.Info.IsGroup {
		chatName = senderName
	}
	if chatName != "" {
		msg.ChatName = proto.String(chatName)
	}

	// is_from_me
	isFromMe := evt.Info.IsFromMe
	msg.IsFromMe = proto.Bool(isFromMe)

	// text & media dari *waE2E.Message
	waMsg := evt.Message
	if waMsg == nil {
		msg.IsBotReply = proto.Bool(false)
		msg.HasMedia = proto.Bool(false)
		return msg
	}

	// is_bot_reply: pesan dari akun bot/sendiri yang merupakan balasan (punya StanzaID di ContextInfo)
	isBotReply := isFromMe && hasQuotedContext(waMsg)
	msg.IsBotReply = proto.Bool(isBotReply)

	switch {
	case waMsg.GetConversation() != "":
		msg.Text = proto.String(waMsg.GetConversation())
	case waMsg.GetExtendedTextMessage() != nil:
		if t := waMsg.GetExtendedTextMessage().GetText(); t != "" {
			msg.Text = proto.String(t)
		}
	case waMsg.GetImageMessage() != nil:
		if c := waMsg.GetImageMessage().GetCaption(); c != "" {
			msg.Text = proto.String(c)
		}
	case waMsg.GetVideoMessage() != nil:
		if c := waMsg.GetVideoMessage().GetCaption(); c != "" {
			msg.Text = proto.String(c)
		}
	case waMsg.GetDocumentMessage() != nil:
		if c := waMsg.GetDocumentMessage().GetCaption(); c != "" {
			msg.Text = proto.String(c)
		}
	}

	mediaItems := make([]ms_models.MessageMedia, 0)
	if img := waMsg.GetImageMessage(); img != nil {
		var buf []byte
		if b != nil && b.Client != nil {
			if data, err := b.Client.Download(ctx, img); err == nil {
				buf = data
			}
		}
		mediaItems = append(mediaItems, buildSimpleMedia("IMAGE", img.GetMimetype(), int64(img.GetFileLength()), "", buf))
	}
	if vid := waMsg.GetVideoMessage(); vid != nil {
		var buf []byte
		if b != nil && b.Client != nil {
			if data, err := b.Client.Download(ctx, vid); err == nil {
				buf = data
			}
		}
		mediaItems = append(mediaItems, buildSimpleMedia("VIDEO", vid.GetMimetype(), int64(vid.GetFileLength()), "", buf))
	}
	if aud := waMsg.GetAudioMessage(); aud != nil {
		var buf []byte
		if b != nil && b.Client != nil {
			if data, err := b.Client.Download(ctx, aud); err == nil {
				buf = data
			}
		}
		mediaItems = append(mediaItems, buildSimpleMedia("AUDIO", aud.GetMimetype(), int64(aud.GetFileLength()), "", buf))
	}
	if doc := waMsg.GetDocumentMessage(); doc != nil {
		var buf []byte
		if b != nil && b.Client != nil {
			if data, err := b.Client.Download(ctx, doc); err == nil {
				buf = data
			}
		}
		name := doc.GetFileName()
		if name == "" {
			name = doc.GetTitle()
		}
		mediaItems = append(mediaItems, buildSimpleMedia("DOCUMENT", doc.GetMimetype(), int64(doc.GetFileLength()), name, buf))
	}

	hasMedia := len(mediaItems) > 0
	msg.HasMedia = proto.Bool(hasMedia)
	if hasMedia {
		msg.Media = &mediaItems
	}

	sended := evt.Info.Timestamp.String()
	msg.CreatedAt = &sended

	bot_session := b.IdBotSession.String()
	msg.SessionID = &bot_session

	return msg
}

func buildSimpleMedia(category, mimeType string, sizeBytes int64, filename string, buffer []byte) ms_models.MessageMedia {
	if sizeBytes <= 0 && len(buffer) > 0 {
		sizeBytes = int64(len(buffer))
	}

	m := ms_models.MessageMedia{
		Category:    proto.String(category),
		BufferMedia: buffer,
	}
	if mimeType != "" {
		m.MimeType = proto.String(mimeType)
	}
	if sizeBytes > 0 {
		m.SizeBytes = proto.Int64(sizeBytes)
	}
	if filename != "" {
		m.OriginalFilename = proto.String(filename)
	}
	if ext := pickExt(mimeType, filename); ext != "" {
		m.Extension = proto.String(ext)
	}
	return m
}

func (b *Bot) IsCanReply() error {
	u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK {
		return fmt.Errorf("Tak boleh reply")
	}

	settings := u.GetSettings()
	if settings == nil {
		return fmt.Errorf("Tak boleh reply")
	}

	if b.IsUserOnline {
		if !*settings.ReplyWhenOnline {
			return fmt.Errorf("Tak boleh reply")
		}
	}

	if !*settings.AutoReplyEnabled {
		return fmt.Errorf("Tak boleh reply")
	}

	return nil
}

func IsExclusionFromJID(userID, jid string) error {
	u, status := cache.GlobalUsersDataCache.GetData(userID)
	if status != http.StatusOK || u == nil {
		return fmt.Errorf("Gagal mendapatkan data Exclusion")
	}

	ce := u.GetChatEntities()
	re := u.GetPrivacyExclusions()

	if d, ok := ce[jid]; ok && d != nil {
		if d.Awasi != nil && !*d.Awasi {
			return fmt.Errorf("Jangan diawasi")
		}

		if d.Relation != nil && *d.Relation != "" {
			if _, oks := re[*d.Relation]; oks {
				return fmt.Errorf("Jangan diawasi")
			}
		}
	} else {
		if _, oks := re["UNKNOWN"]; oks {
			return fmt.Errorf("Jangan diawasi")
		}
	}

	return nil // Boleh diawasi
}

func ResolveJID(jid types.JID, isParent bool) (string, string, error) {
	clean := jid.ToNonAD()

	if clean.IsEmpty() || strings.TrimSpace(clean.User) == "" {
		return "", "", fmt.Errorf("jid kosong atau bukan chat valid: %s", jid.String())
	}

	cleanStr := clean.String()

	switch clean.Server {
	case types.DefaultUserServer, types.HiddenUserServer:
		return models_enums.KindContact, cleanStr, nil

	case types.GroupServer:
		if isParent {
			return models_enums.KindCommunity, cleanStr, nil
		}
		return models_enums.KindGroup, cleanStr, nil

	default:
		return "", "", fmt.Errorf("server jid tidak diizinkan (%s): %s", clean.Server, cleanStr)
	}
}

func IsCaptureAllowed(ext string, settings *pg_models.UserSettings) bool {

	mediaType := helper.GetMediaCategory(ext)
	switch mediaType {
	case "IMAGES":
		if !*settings.CaptureImages {
			return false
		}
	case "VIDEO":
		if !*settings.CaptureVideo {
			return false
		}
	case "AUDIO":
		if !*settings.CaptureAudio {
			return false
		}
	case "DOCUMENT":
		if !*settings.CaptureDocuments {
			return false
		}
	default:
		return false
	}

	return true
}
