package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"

	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/gemini"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

const scanBatch = 20

type chatCandidate struct{ jid, name, kind, nomor string }

type relationItem struct {
	ID       int    `json:"id"`
	Relation string `json:"relation"`
}

var validRelation = map[string]bool{
	"FRIEND": true, "FAMILY": true, "PARTNER": true, "WORK_PARTNER": true,
	"PRODUCTIVE": true, "TRANSACTIONAL": true, "UNKNOWN": true,
}

// scanChats = flow Pengenalan Kontak, Grup, Komunitas. Yang sudah ada di cache (termasuk yang
// dikecualikan) dilewati, jadi aman dijalankan lagi setelah restart.
func (b *Bot) scanChats() {
	model := b.summarizeModel()
	if b.ai.Load() == nil || model == "" {
		return
	}
	time.Sleep(15 * time.Second) // beri waktu app-state sync mengisi daftar kontak
	ctx := b.ctx

	known := func(jid string) bool { _, ok := b.m.Cache.EntityByJID(b.userID, jid); return ok }
	var contacts, groups, communities []chatCandidate

	if all, err := b.wa.Store.Contacts.GetAllContacts(ctx); err == nil {
		for jid, c := range all {
			if jid.Server != types.DefaultUserServer || (b.wa.Store.ID != nil && jid.User == b.wa.Store.ID.User) || known(jid.String()) {
				continue
			}
			name := firstNonEmpty(c.FullName, c.FirstName, c.PushName, c.BusinessName, jid.User)
			contacts = append(contacts, chatCandidate{jid.String(), name, "CONTACT", jid.User})
		}
	}
	if gs, err := b.wa.GetJoinedGroups(ctx); err == nil {
		for _, g := range gs {
			if known(g.JID.String()) {
				continue
			}
			c := chatCandidate{jid: g.JID.String(), name: g.Name}
			if g.IsParent {
				c.kind = "COMMUNITY"
				communities = append(communities, c)
			} else {
				c.kind = "GROUP"
				groups = append(groups, c)
			}
		}
	}

	for _, set := range [][]chatCandidate{contacts, groups, communities} {
		for i := 0; i < len(set); i += scanBatch {
			end := min(i+scanBatch, len(set))
			if err := b.classifyChats(model, set[i:end]); err != nil {
				log.Printf("scan chat %s: %v", b.userID, err)
				if ctx.Err() != nil || err == errQuota {
					return
				}
			}
		}
	}

	// ambil ulang privacy_relation_exclusions (gagal / kosong = lewati)
	if ex, err := b.m.Core.PrivacyExclusions(ctx, b.userID); err == nil && len(ex) > 0 {
		b.m.Cache.Write(b.userID, func(d *cache.UserData) {
			d.PrivacyExclusions = map[int64]pg.PrivacyRelationExclusion{}
			for _, x := range ex {
				if x.ID != nil {
					d.PrivacyExclusions[*x.ID] = x
				}
			}
		})
	}
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// classifyChats: satu payload (maks 20) -> AI -> simpan ke core-api -> cache.
func (b *Bot) classifyChats(model string, batch []chatCandidate) error {
	if _, err := b.waitSlot(b.ctx, model); err != nil {
		return err
	}
	kind := map[string]string{"CONTACT": "kontak", "GROUP": "grup", "COMMUNITY": "komunitas"}[batch[0].kind]
	var sb strings.Builder
	fmt.Fprintf(&sb, "Tentukan jenis hubungan pengguna dengan tiap %s di bawah. Pilihan: FRIEND, FAMILY, PARTNER, WORK_PARTNER, PRODUCTIVE, TRANSACTIONAL", kind)
	if batch[0].kind == "CONTACT" {
		sb.WriteString(", UNKNOWN")
	}
	sb.WriteString(".\nBalas HANYA JSON array: [{\"id\":0,\"relation\":\"FRIEND\"}]\n\n")
	for i, c := range batch {
		fmt.Fprintf(&sb, "[%d] %s\n", i, c.name)
	}
	out, err := b.generate(b.ctx, model, gemini.Text(sb.String()))
	if err != nil {
		return err
	}
	items, err := jsonArray[relationItem](out)
	if err != nil {
		return err
	}

	now := time.Now()
	var ents []pg.ChatEntities
	for _, it := range items {
		if it.ID < 0 || it.ID >= len(batch) || !validRelation[it.Relation] {
			continue
		}
		c := batch[it.ID]
		if c.kind != "CONTACT" && it.Relation == "UNKNOWN" {
			continue
		}
		e := pg.ChatEntities{
			WaJid: ptr(c.jid), Kind: ptr(c.kind), DisplayName: ptr(c.name), Relation: ptr(it.Relation),
			ClassifiedAt: &now, ClassifiedBy: ptr("AI"), Awasi: ptr(true),
		}
		if c.nomor != "" {
			e.Nomor = ptr(c.nomor)
		}
		ents = append(ents, e)
	}
	if len(ents) == 0 {
		return nil
	}
	saved, err := b.m.Core.SaveChatEntities(b.ctx, b.userID, ents)
	if err != nil {
		return err // belum dikonfirmasi core-api: jangan di-cache
	}
	b.m.Cache.Write(b.userID, func(d *cache.UserData) {
		for _, e := range saved {
			d.ChatEntities[e.ID.String()] = e
		}
	})
	return nil
}
