package bot

import (
	"context"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"

	mio "Murot-pa/bot-whatsapp/internal/models/mio"
	ms "Murot-pa/bot-whatsapp/internal/models/ms"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

const (
	recentTTL  = 15 * time.Minute // cache pesan untuk event edit / hapus
	idleWindow = 5 * time.Minute  // "idle" = belum ada pesan keluar pengguna selama ini
	maxAIMedia = 15 << 20         // lampiran lebih besar tidak dikirim ke AI
)

// entry = satu pesan yang sedang / sudah diproses (cache 15 menit).
type entry struct {
	mu       sync.Mutex
	doc      ms.Message
	jid      string
	fromMe   bool
	reply    bool // bot boleh membalas
	media    []aiMedia
	threat   string
	txType   string
	ingested bool
	inBuffer bool
	deleted  bool
	expires  time.Time
}

type aiMedia struct {
	Mime string
	Data []byte
}

type mediaInfo struct {
	Category string // IMAGE | DOCUMENT | AUDIO | VIDEO
	Mime     string
	Filename string
}

var unsafeID = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

func docID(userID, waID string) string { return userID + "_" + unsafeID.ReplaceAllString(waID, "_") }

func textOf(m *waE2E.Message) string {
	switch {
	case m.GetConversation() != "":
		return m.GetConversation()
	case m.GetExtendedTextMessage().GetText() != "":
		return m.GetExtendedTextMessage().GetText()
	case m.GetImageMessage().GetCaption() != "":
		return m.GetImageMessage().GetCaption()
	case m.GetVideoMessage().GetCaption() != "":
		return m.GetVideoMessage().GetCaption()
	case m.GetDocumentMessage().GetCaption() != "":
		return m.GetDocumentMessage().GetCaption()
	}
	return ""
}

func mediaOf(m *waE2E.Message) (whatsmeow.DownloadableMessage, mediaInfo) {
	switch {
	case m.GetImageMessage() != nil:
		return m.GetImageMessage(), mediaInfo{Category: "IMAGE", Mime: m.GetImageMessage().GetMimetype()}
	case m.GetVideoMessage() != nil:
		return m.GetVideoMessage(), mediaInfo{Category: "VIDEO", Mime: m.GetVideoMessage().GetMimetype()}
	case m.GetAudioMessage() != nil:
		return m.GetAudioMessage(), mediaInfo{Category: "AUDIO", Mime: m.GetAudioMessage().GetMimetype()}
	case m.GetDocumentMessage() != nil:
		d := m.GetDocumentMessage()
		return d, mediaInfo{Category: "DOCUMENT", Mime: d.GetMimetype(), Filename: d.GetFileName()}
	}
	return nil, mediaInfo{}
}

// ekstensi yang diizinkan core-api: jpg jpeg png webp pdf ogg opus mp3 m4a mp4
var mimeExt = map[string]string{
	"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp",
	"application/pdf": ".pdf", "audio/ogg": ".ogg", "audio/opus": ".opus",
	"audio/mpeg": ".mp3", "audio/mp4": ".m4a", "audio/x-m4a": ".m4a", "video/mp4": ".mp4",
}

func mimeBase(m string) string { return strings.TrimSpace(strings.SplitN(m, ";", 2)[0]) }

func captureAllowed(s pg.UserSettings, category string) bool {
	on := func(p *bool) bool { return p != nil && *p }
	switch category {
	case "IMAGE":
		return on(s.CaptureImages)
	case "DOCUMENT":
		return on(s.CaptureDocuments)
	case "AUDIO":
		return on(s.CaptureAudio)
	case "VIDEO":
		return on(s.CaptureVideo)
	}
	return false
}

func (b *Bot) idle() bool {
	last := b.lastOutgoing.Load()
	return last == 0 || time.Since(time.Unix(last, 0)) > idleWindow
}

func (b *Bot) wasBotSent(id string) bool {
	b.sentMu.Lock()
	defer b.sentMu.Unlock()
	_, ok := b.sentIDs[id]
	return ok
}

func (b *Bot) markBotSent(id string) {
	b.sentMu.Lock()
	defer b.sentMu.Unlock()
	b.sentIDs[id] = time.Now().Add(recentTTL)
}

func (b *Bot) recentGet(waID string) *entry {
	b.recentMu.Lock()
	defer b.recentMu.Unlock()
	return b.recent[waID]
}

func (b *Bot) gcRecent() {
	now := time.Now()
	b.recentMu.Lock()
	for id, e := range b.recent {
		if now.After(e.expires) {
			delete(b.recent, id)
		}
	}
	b.recentMu.Unlock()
	b.sentMu.Lock()
	for id, t := range b.sentIDs {
		if now.After(t) {
			delete(b.sentIDs, id)
		}
	}
	b.sentMu.Unlock()
}

// excluded: ruang obrolan masuk daftar pengecualian (awasi=false atau relasi dikecualikan).
func (b *Bot) excluded(jid string, isGroup bool) (ent *pg.ChatEntities, kind, relation string, skip bool) {
	kind, relation = "CONTACT", "UNKNOWN" // belum ada di cache = tidak ada di kontak = unknown
	if isGroup {
		kind = "GROUP"
	}
	if e, ok := b.m.Cache.EntityByJID(b.userID, jid); ok {
		ent = &e
		if str(e.Kind) != "" {
			kind = str(e.Kind)
		}
		if str(e.Relation) != "" {
			relation = str(e.Relation)
		}
	}
	return ent, kind, relation, b.m.Cache.Excluded(b.userID, ent, relation)
}

// handleMessage = flow Menerima Pesan / Mendeteksi Pengeditan / Mendeteksi Penghapusan.
func (b *Bot) handleMessage(evt *events.Message) {
	if evt.Message == nil {
		return
	}
	pm := evt.Message.GetProtocolMessage()
	switch {
	case pm != nil && pm.GetType() == waE2E.ProtocolMessage_REVOKE:
		b.onDelete(evt, pm.GetKey().GetID())
	case pm != nil && evt.IsEdit:
		b.onEdit(evt, pm.GetKey().GetID(), pm.GetEditedMessage())
	default:
		b.onNew(evt)
	}
}

func (b *Bot) onNew(evt *events.Message) {
	text := textOf(evt.Message)
	dl, info := mediaOf(evt.Message)
	if text == "" && dl == nil {
		return // kosong dan tanpa media = tidak valid
	}
	if at := b.pairedAt.Load(); at != 0 && evt.Info.Timestamp.Before(time.Unix(0, at)) {
		return // sebelum waktu pairing aktif
	}
	jid := evt.Info.Chat.String()
	ent, kind, relation, skip := b.excluded(jid, evt.Info.IsGroup)
	if skip {
		return
	}

	waID := evt.Info.ID
	fromMe := evt.Info.IsFromMe
	botReply := fromMe && b.wasBotSent(waID)
	if fromMe && !botReply {
		b.lastOutgoing.Store(time.Now().Unix())
	}

	uid, sid, id, now := b.userID, b.sessionID, docID(b.userID, waID), time.Now().UTC().Format(time.RFC3339)
	f := false
	e := &entry{
		jid: jid, fromMe: fromMe, expires: time.Now().Add(recentTTL),
		doc: ms.Message{
			ID: &id, UserID: &uid, SessionID: &sid, WAMessageID: &waID, ChatJID: &jid,
			SenderJID: ptr(evt.Info.Sender.String()), SenderName: ptr(evt.Info.PushName),
			IsFromMe: &fromMe, IsBotReply: &botReply, Kind: &kind, Relation: &relation,
			HasMedia: &f, Seen: &f, CreatedAt: &now,
		},
	}
	if text != "" {
		e.doc.Text = &text
	}
	if ent != nil {
		e.doc.ChatEntitiesID = ptr(ent.ID.String())
		e.doc.ChatName, e.doc.Nomor = ent.DisplayName, ent.Nomor
	} else if evt.Info.PushName != "" && !evt.Info.IsGroup {
		e.doc.ChatName = ptr(evt.Info.PushName)
	}
	st := b.settings()
	e.reply = !fromMe && !evt.Info.IsGroup && st.AutoReplyEnabled != nil && *st.AutoReplyEnabled &&
		((st.ReplyWhenOnline != nil && *st.ReplyWhenOnline) || b.idle())

	b.recentMu.Lock()
	b.recent[waID] = e
	b.recentMu.Unlock()

	go b.process(e, dl, info, st)
}

// process: media -> (klasifikasi) -> kirim ke core-api.
func (b *Bot) process(e *entry, dl whatsmeow.DownloadableMessage, info mediaInfo, st pg.UserSettings) {
	select {
	case b.sem <- struct{}{}:
		defer func() { <-b.sem }()
	case <-b.ctx.Done():
		return
	}
	if dl != nil && captureAllowed(st, info.Category) {
		b.captureMedia(e, dl, info)
	}
	if e.fromMe || b.ai.Load() == nil {
		b.finish(e, nil)
		return
	}
	b.route(e)
}

func (b *Bot) captureMedia(e *entry, dl whatsmeow.DownloadableMessage, info mediaInfo) {
	ext, ok := mimeExt[mimeBase(info.Mime)]
	if !ok {
		return // ekstensi tidak diizinkan
	}
	data, err := b.wa.Download(b.ctx, dl)
	if err != nil {
		log.Printf("download media %s: %v", b.userID, err)
		return
	}
	mediaID := uuid.Must(uuid.NewV7()).String()
	req := mio.Media{UserId: &b.userID, Category: &info.Category, MessageId: &mediaID, Extension: &ext}
	up, err := b.m.Core.UploadMedia(b.ctx, req, mimeBase(info.Mime), data)
	if err != nil {
		log.Printf("upload media %s: %v", b.userID, err)
		return
	}
	key, size, mime := up.GenerateKey(), int64(len(data)), mimeBase(info.Mime)
	cat, extNoDot := info.Category, strings.TrimPrefix(ext, ".")
	item := ms.MessageMedia{MediaID: &mediaID, ObjectKey: &key, Category: &cat, Extension: &extNoDot, MimeType: &mime, SizeBytes: &size}
	if info.Filename != "" {
		item.OriginalFilename = ptr(info.Filename)
	}
	e.mu.Lock()
	media := []ms.MessageMedia{item}
	if e.doc.Media != nil {
		media = append(*e.doc.Media, item)
	}
	e.doc.Media, e.doc.HasMedia = &media, ptr(true)
	if len(data) <= maxAIMedia {
		e.media = append(e.media, aiMedia{Mime: mime, Data: data})
	}
	e.mu.Unlock()
}

// route: mode unsafe = langsung di-prompt; mode safe = masuk buffer.
func (b *Bot) route(e *entry) {
	if b.unsafeMode() {
		b.classify(b.modelFor(e), []*entry{e})
		b.maybeReply(e)
		return
	}
	e.mu.Lock()
	hasMedia := len(e.media) > 0
	e.inBuffer = true
	e.mu.Unlock()
	if hasMedia {
		b.withMedia.push(e)
	} else {
		b.textOnly.push(e)
	}
	if e.reply {
		b.respond.push(e)
	}
}

// onEdit: ID tidak ada di cache -> abaikan. Ada -> analisa ulang lalu kirim pembaruan.
func (b *Bot) onEdit(evt *events.Message, origID string, edited *waE2E.Message) {
	text := textOf(edited)
	if text == "" {
		return
	}
	e := b.recentGet(origID)
	if e == nil {
		return
	}
	if _, _, _, skip := b.excluded(e.jid, evt.Info.IsGroup); skip {
		return
	}
	now := strconv.FormatInt(time.Now().Unix(), 10)
	e.mu.Lock()
	if e.deleted {
		e.mu.Unlock()
		return
	}
	e.doc.Text, e.doc.EditedAt = &text, &now
	reanalyze := e.ingested && !e.inBuffer // masih di buffer: teks baru ikut terbawa
	pending := !e.ingested
	e.mu.Unlock()

	switch {
	case pending:
	case e.fromMe || b.ai.Load() == nil:
		go b.finish(e, nil)
	case reanalyze:
		go b.route(e)
	}
}

// onDelete: hapus selalu diteruskan ke core-api (data tidak ada = dianggap selesai).
func (b *Bot) onDelete(evt *events.Message, waID string) {
	if waID == "" {
		return
	}
	if _, _, _, skip := b.excluded(evt.Info.Chat.String(), evt.Info.IsGroup); skip {
		return
	}
	b.recentMu.Lock()
	e := b.recent[waID]
	delete(b.recent, waID)
	b.recentMu.Unlock()
	if e != nil {
		e.mu.Lock()
		e.deleted = true
		e.mu.Unlock()
	}
	go func() {
		ctx, cancel := context.WithTimeout(b.ctx, 15*time.Second)
		defer cancel()
		if err := b.m.Core.DeleteMessage(ctx, docID(b.userID, waID)); err != nil {
			log.Printf("hapus pesan %s: %v", b.userID, err)
		}
	}()
}

func ptr[T any](v T) *T { return &v }
