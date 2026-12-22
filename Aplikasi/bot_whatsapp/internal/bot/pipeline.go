package bot

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"Murot-pa/bot-whatsapp/internal/aimodel"
	"Murot-pa/bot-whatsapp/internal/enums"
	"Murot-pa/bot-whatsapp/internal/gemini"
)

// buffer = antrean pesan untuk mode safe_well_monitoring (aman dipakai banyak goroutine).
type buffer struct {
	mu    sync.RWMutex
	items []*entry
}

func (q *buffer) push(e *entry) {
	q.mu.Lock()
	q.items = append(q.items, e)
	q.mu.Unlock()
}

func (q *buffer) len() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.items)
}

// take mengambil pesan dari depan sampai batas token / jumlah. Pesan yang sudah dihapus dibuang.
func (q *buffer) take(maxTokens, maxItems int) []*entry {
	q.mu.Lock()
	defer q.mu.Unlock()
	var out []*entry
	used, i := 0, 0
	for ; i < len(q.items) && len(out) < maxItems; i++ {
		e := q.items[i]
		e.mu.Lock()
		dead, cost := e.deleted, e.tokens()
		e.mu.Unlock()
		if dead {
			continue
		}
		if len(out) > 0 && used+cost > maxTokens {
			break
		}
		used += cost
		out = append(out, e)
	}
	q.items = q.items[i:]
	return out
}

// perkiraan kasar: 1 token ~ 3 karakter, media ~ 1500 token. Pemanggil memegang e.mu.
func (e *entry) tokens() int {
	n := 60
	if e.doc.Text != nil {
		n += len(*e.doc.Text) / 3
	}
	return n + 1500*len(e.media)
}

func (b *Bot) textModel() string      { return str(b.pref().TextModel) }
func (b *Bot) mediaModel() string     { return str(b.pref().MediaModel) }
func (b *Bot) summarizeModel() string { return str(b.pref().SummarizeModel) }

// modelFor: pesan dengan lampiran dianalisa model media, selain itu model teks.
func (b *Bot) modelFor(e *entry) string {
	e.mu.Lock()
	hasMedia := len(e.media) > 0
	e.mu.Unlock()
	if hasMedia {
		return b.mediaModel()
	}
	return b.textModel()
}

type classification struct {
	ID               int    `json:"id"`
	ChatType         string `json:"chat_type"`
	Urgency          string `json:"urgency"`
	ThreatLevel      string `json:"threat_level"`
	ProductiveReason string `json:"productive_reason"`
	TransactionType  string `json:"transaction_type"`
}

var (
	validUrgency = map[string]bool{"URGENT": true, "PENTING": true, "BIASA_SAJA": true, "TIDAK_PENTING": true}
	validThreat  = map[string]bool{"LOW": true, "MEDIUM": true, "HIGH": true}
)

// classify dipakai mode unsafe: langsung di-prompt tanpa menunggu giliran, tapi tetap dihitung ke RPD.
func (b *Bot) classify(model string, items []*entry) {
	b.slot(model) // memastikan catatan pemakaian ada
	b.reserve(model)
	b.classifyBatch(model, items)
}

func (b *Bot) classifyBatch(model string, items []*entry) {
	parts := []gemini.Part{gemini.Text(b.instr() + "\n\nPesan:\n")}
	for i, e := range items {
		e.mu.Lock()
		line := fmt.Sprintf("[%d] jenis=%s relasi=%s dari=%s: %s", i, str(e.doc.Kind), str(e.doc.Relation), str(e.doc.SenderName), str(e.doc.Text))
		media := append([]aiMedia(nil), e.media...)
		e.mu.Unlock()
		parts = append(parts, gemini.Text(line))
		for _, m := range media {
			parts = append(parts, gemini.Part{Mime: m.Mime, Data: m.Data})
		}
	}
	byID := map[int]classification{}
	if out, err := b.generate(b.ctx, model, parts...); err == nil {
		if cs, err := jsonArray[classification](out); err == nil {
			for _, c := range cs {
				byID[c.ID] = c
			}
		} else {
			log.Printf("parse klasifikasi %s: %v", b.userID, err)
		}
	}
	for i, e := range items { // gagal/tidak ada hasil: pesan tetap dicatat tanpa klasifikasi
		if c, ok := byID[i]; ok {
			b.finish(e, &c)
		} else {
			b.finish(e, nil)
		}
	}
}

// finish menerapkan klasifikasi lalu mengirim pesan (baru / diupdate) ke core-api dan NRT ke dashboard.
func (b *Bot) finish(e *entry, c *classification) {
	e.mu.Lock()
	if e.deleted {
		e.mu.Unlock()
		return
	}
	if c != nil {
		if strings.HasPrefix(c.ChatType, "OBROLAN_") {
			e.doc.ChatType = ptr(c.ChatType)
		}
		if validUrgency[c.Urgency] {
			e.doc.Urgency = ptr(c.Urgency)
		}
		if c.ProductiveReason != "" && c.ChatType == "OBROLAN_PRODUCTIVE" {
			e.doc.ProductiveReason = ptr(c.ProductiveReason)
		}
		if validThreat[c.ThreatLevel] {
			e.threat = c.ThreatLevel
		}
		e.txType = c.TransactionType
	}
	update := e.ingested
	doc := e.doc
	threat, tx := e.threat, e.txType
	e.mu.Unlock()

	ctx, cancel := context.WithTimeout(b.ctx, 15*time.Second)
	defer cancel()
	var err error
	if update {
		err = b.m.Core.UpdateMessage(ctx, str(doc.ID), doc) // status "diupdate"
	} else {
		err = b.m.Core.CreateMessage(ctx, doc)
	}
	if err != nil {
		log.Printf("kirim pesan ke core-api %s: %v", b.userID, err) // gagal = abaikan
		return
	}
	e.mu.Lock()
	e.ingested, e.inBuffer, e.media = true, false, nil
	e.mu.Unlock()

	if c != nil {
		b.m.Notify(b.userID, enums.EventNRT, map[string]string{
			"chat_type": str(doc.ChatType), "chat_kind": str(doc.Kind), "relation_label": str(doc.Relation),
			"urgency_level": str(doc.Urgency), "transaction_type": tx, "threat_level": threat,
			"chat_jid": str(doc.ChatJID), "wa_message_id": str(doc.WAMessageID),
		})
	}
}

// flushAll dipanggil tiap detik: kirim satu batch per buffer kalau giliran modelnya sudah tiba.
func (b *Bot) flushAll() {
	if !b.paired.Load() || b.ai.Load() == nil {
		return
	}
	b.flush(0, &b.textOnly, b.textModel(), b.classifyBatch)
	b.flush(1, &b.withMedia, b.mediaModel(), b.classifyBatch)
	b.flush(2, &b.respond, b.textModel(), b.replyBatch)
}

func (b *Bot) flush(idx int, q *buffer, model string, run func(string, []*entry)) {
	if model == "" || q.len() == 0 || !b.inflight[idx].CompareAndSwap(false, true) {
		return
	}
	ready, maxTok, _ := b.slot(model)
	if !ready {
		b.inflight[idx].Store(false)
		return
	}
	items := q.take(maxTok, 40)
	if len(items) == 0 {
		b.inflight[idx].Store(false)
		return
	}
	b.reserve(model)
	go func() {
		defer b.inflight[idx].Store(false)
		run(model, items)
	}()
}

func (b *Bot) canReply() bool {
	st := b.settings()
	return st.AutoReplyEnabled != nil && *st.AutoReplyEnabled &&
		((st.ReplyWhenOnline != nil && *st.ReplyWhenOnline) || b.idle())
}

func (b *Bot) maybeReply(e *entry) {
	if e.reply {
		b.replyBatch(b.textModel(), []*entry{e})
	}
}

type replyItem struct {
	ID    int    `json:"id"`
	Reply string `json:"reply"`
}

// replyBatch membuat balasan sesuai persona pengguna lalu mengirimnya lewat WhatsApp.
func (b *Bot) replyBatch(model string, items []*entry) {
	if model == "" || !aimodel.Allows(model, aimodel.Reply) {
		return
	}
	st := b.settings()
	var sb strings.Builder
	sb.WriteString("Kamu membalas pesan WhatsApp atas nama pengguna saat dia sedang tidak aktif.\n")
	for _, kv := range [][2]string{
		{"Deskripsi persona", str(st.IdlePersonaDescription)},
		{"Gaya bahasa", str(st.IdlePersonaStyle)},
		{"Batasan", str(st.IdlePersonaBoundaries)},
	} {
		if kv[1] != "" {
			sb.WriteString(kv[0] + ": " + kv[1] + "\n")
		}
	}
	sb.WriteString(`Balas HANYA JSON array: [{"id":0,"reply":"teks balasan"}]. Jika pesan tidak perlu dibalas, isi reply dengan SKIP.` + "\n\nPesan:\n")
	for i, e := range items {
		e.mu.Lock()
		fmt.Fprintf(&sb, "[%d] %s: %s\n", i, str(e.doc.SenderName), str(e.doc.Text))
		e.mu.Unlock()
	}
	out, err := b.generate(b.ctx, model, gemini.Text(sb.String()))
	if err != nil {
		return
	}
	rs, err := jsonArray[replyItem](out)
	if err != nil {
		log.Printf("parse balasan %s: %v", b.userID, err)
		return
	}
	for _, r := range rs {
		text := strings.TrimSpace(r.Reply)
		if r.ID < 0 || r.ID >= len(items) || text == "" || strings.EqualFold(text, "SKIP") || !b.canReply() {
			continue
		}
		if _, err := b.sendText(b.ctx, items[r.ID].jid, text); err != nil {
			log.Printf("balas %s: %v", b.userID, err)
		}
	}
}
