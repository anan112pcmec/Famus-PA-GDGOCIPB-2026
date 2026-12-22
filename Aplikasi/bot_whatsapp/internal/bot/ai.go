package bot

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"Murot-pa/bot-whatsapp/internal/aimodel"
	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/crypto"
	"Murot-pa/bot-whatsapp/internal/enums"
	"Murot-pa/bot-whatsapp/internal/gemini"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"

	"github.com/google/uuid"
	"net/http"
)

const maxAttempts = 3 // gagal 3x berturut-turut -> unpair

// batas default kalau model belum tercatat di model_rate_limit. ASUMSI, sesuaikan.
var defaultLimit = cache.RateLimit{RPD: 200, TPM: 10000}

var (
	errNoAI       = errors.New("AI belum terhubung")
	errQuota      = errors.New("kuota harian model habis")
	errDecrypt    = errors.New("key gagal didekripsi")
	wib           = loadZone("Asia/Jakarta", "WIB", 7*3600)
	pacific       = loadZone("America/Los_Angeles", "PT", -8*3600)
	errBindFailed = enums.NewError(http.StatusUnprocessableEntity, "key_gagal_didekripsi_atau_ditolak_gemini", "gemini key tidak bisa dipakai")
)

func loadZone(name, fallback string, offset int) *time.Location {
	if l, err := time.LoadLocation(name); err == nil {
		return l
	}
	return time.FixedZone(fallback, offset)
}

type modelUse struct {
	day    string
	used   int
	nextAt time.Time
}

func untilPacificMidnight(now time.Time) time.Duration {
	p := now.In(pacific)
	next := time.Date(p.Year(), p.Month(), p.Day()+1, 0, 0, 0, 0, pacific)
	return next.Sub(now)
}

func (b *Bot) limit(model string) cache.RateLimit {
	if rl, ok := b.m.Cache.RateLimit(model); ok {
		return rl
	}
	return defaultLimit
}

// slot: apakah model boleh dipanggil sekarang, dan batas token per prompt (= TPM).
// Jarak antar prompt = sisa waktu sampai 00:00 Pasifik / sisa RPD.
func (b *Bot) slot(model string) (ready bool, maxTokens int, wait time.Duration) {
	now := time.Now()
	b.useMu.Lock()
	defer b.useMu.Unlock()
	u := b.usage[model]
	day := now.In(pacific).Format("2006-01-02")
	if u == nil || u.day != day {
		u = &modelUse{day: day}
		b.usage[model] = u
	}
	rl := b.limit(model)
	remaining := rl.RPD - u.used
	if remaining <= 0 {
		return false, rl.TPM, untilPacificMidnight(now)
	}
	if now.Before(u.nextAt) {
		return false, rl.TPM, u.nextAt.Sub(now)
	}
	return true, rl.TPM, 0
}

func (b *Bot) reserve(model string) {
	now := time.Now()
	b.useMu.Lock()
	defer b.useMu.Unlock()
	u := b.usage[model]
	if u == nil {
		return
	}
	u.used++
	remaining := b.limit(model).RPD - u.used
	interval := time.Second
	if remaining > 0 {
		if iv := untilPacificMidnight(now) / time.Duration(remaining); iv > interval {
			interval = iv
		}
	}
	u.nextAt = now.Add(interval)
}

// waitSlot menunggu giliran model (dipakai alur yang boleh menunggu, mis. scan kontak).
func (b *Bot) waitSlot(ctx context.Context, model string) (int, error) {
	for {
		ready, maxTok, wait := b.slot(model)
		if ready {
			b.reserve(model)
			return maxTok, nil
		}
		if wait > 6*time.Hour || b.limit(model).RPD-b.usedToday(model) <= 0 {
			return 0, errQuota
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (b *Bot) usedToday(model string) int {
	b.useMu.Lock()
	defer b.useMu.Unlock()
	if u := b.usage[model]; u != nil {
		return u.used
	}
	return 0
}

// generate memanggil model dengan retry. Gagal 3x -> unpair (Gemini bermasalah).
func (b *Bot) generate(ctx context.Context, model string, parts ...gemini.Part) (string, error) {
	ai := b.ai.Load()
	if ai == nil {
		return "", errNoAI
	}
	var last error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		out, err := ai.Generate(ctx, model, parts...)
		if err == nil {
			return out, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		last = err
		log.Printf("gemini %s (%s) percobaan %d: %v", b.userID, model, attempt, err)
		if attempt == 1 {
			b.m.Notify(b.userID, enums.EventLLMCredential, map[string]string{"status": "DEGRADED"})
		}
		if attempt < maxAttempts {
			b.m.Notify(b.userID, enums.EventLLMCredential, map[string]any{"status": "RETRYING", "attempt": attempt})
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(time.Duration(attempt) * 3 * time.Second):
			}
		}
	}
	b.llmBroken()
	return "", last
}

// llmBroken: Gemini gagal sampai batas -> unpair, kabari dashboard dan email.
func (b *Bot) llmBroken() {
	if !b.reason.CompareAndSwap(int32(stopNone), int32(stopUnpair)) {
		return
	}
	b.m.Notify(b.userID, enums.EventLLMCredential, map[string]string{"status": "REVOKED_UNPAIRED"})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := b.m.Core.SendEmail(ctx, b.userID, "gemini_bermasalah"); err != nil {
			log.Printf("email %s: %v", b.userID, err)
		}
	}()
	b.cancel()
}

// bindAI: dekripsi key, uji tiap model yang dipakai preferensi, susun instruksi.
// errDecrypt = gagal dekripsi (bot tetap hidup tanpa AI); errBindFailed = key/model ditolak.
func (b *Bot) bindAI(ctx context.Context, cred pg.UserAICredential) error {
	userID, err := uuid.Parse(b.userID)
	if err != nil || cred.GeminiAPIKeyEnc == nil {
		return errDecrypt
	}
	key, err := crypto.DecryptAPIKey(b.m.cfg.ServerKeyAES, userID, *cred.GeminiAPIKeyEnc)
	if err != nil {
		log.Printf("dekripsi key %s: %v", b.userID, err)
		return errDecrypt
	}
	ai := gemini.New(key)
	pref := b.pref()
	seen := map[string]bool{}
	for _, m := range []string{str(pref.TextModel), str(pref.MediaModel), str(pref.SummarizeModel)} {
		if m == "" || seen[m] {
			continue
		}
		seen[m] = true
		if err := ai.Ping(ctx, m); err != nil {
			log.Printf("binding gemini %s (%s): %v", b.userID, m, err)
			return errBindFailed
		}
	}
	b.ai.Store(ai)
	b.composeInstruction()
	return nil
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (b *Bot) pref() (p pg.UserModelPreference) {
	b.m.Cache.Read(b.userID, func(d *cache.UserData) { p = d.ModelPreference })
	return p
}

func (b *Bot) settings() (s pg.UserSettings) {
	b.m.Cache.Read(b.userID, func(d *cache.UserData) { s = d.Settings })
	return s
}

func (b *Bot) unsafeMode() bool { return str(b.pref().Mode) == aimodel.ModeUnsafe }

const defaultClassifySkill = `Kamu menganalisa pesan WhatsApp milik pengguna. Untuk setiap pesan tentukan:
- chat_type: jenis obrolan, selalu diawali "OBROLAN_" (mis. OBROLAN_PRODUCTIVE)
- urgency: URGENT | PENTING | BIASA_SAJA | TIDAK_PENTING
- threat_level: LOW | MEDIUM | HIGH (potensi penipuan, ancaman, atau bahaya)
- productive_reason: alasan singkat, hanya bila chat_type OBROLAN_PRODUCTIVE
- transaction_type: hanya bila ada transaksi uang dan pelacakan transaksi aktif
Balas HANYA JSON array tanpa teks lain, satu objek per pesan: [{"id":0,"chat_type":"...","urgency":"...","threat_level":"...","productive_reason":"","transaction_type":""}]`

func (b *Bot) skill(name string) string {
	raw, err := os.ReadFile(filepath.Join(b.m.cfg.SkillsDir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

// composeInstruction menyusun skill klasifikasi + preferensi pengguna. Gemini lewat REST tidak
// menyimpan "skill", jadi instruksi ini disertakan di setiap prompt.
func (b *Bot) composeInstruction() {
	var cp pg.UserConstraintPrompt
	var st pg.UserSettings
	b.m.Cache.Read(b.userID, func(d *cache.UserData) { cp, st = d.ConstraintPrompt, d.Settings })

	var sb strings.Builder
	if s := b.skill("klasifikasi.SKILL.txt"); s != "" {
		sb.WriteString(s)
	} else {
		sb.WriteString(defaultClassifySkill)
	}
	sb.WriteString("\n\nPreferensi pengguna:\n")
	if s := b.skill("preferensi_pengguna.SKILL.txt"); s != "" {
		sb.WriteString(s + "\n")
	}
	for _, kv := range [][2]string{
		{"Aturan jenis obrolan", str(cp.ChatTypePrompt)},
		{"Aturan ancaman", str(cp.ThreatLevelPrompt)},
		{"Aturan transaksi", str(cp.TransactionPrompt)},
		{"Sensitivitas ancaman", str(st.ThreatSensitivity)},
	} {
		if kv[1] != "" {
			sb.WriteString("- " + kv[0] + ": " + kv[1] + "\n")
		}
	}
	if st.TrackTransactions != nil && *st.TrackTransactions {
		sb.WriteString("- Pelacakan transaksi: aktif\n")
	} else {
		sb.WriteString("- Pelacakan transaksi: nonaktif (kosongkan transaction_type)\n")
	}
	s := sb.String()
	b.instruction.Store(&s)
}

func (b *Bot) instr() string {
	if p := b.instruction.Load(); p != nil {
		return *p
	}
	return defaultClassifySkill
}

// jsonArray mengambil array JSON pertama dari jawaban model (boleh dibungkus ```).
func jsonArray[T any](out string) ([]T, error) {
	i, j := strings.Index(out, "["), strings.LastIndex(out, "]")
	if i < 0 || j < i {
		return nil, errors.New("jawaban bukan JSON array")
	}
	var v []T
	return v, json.Unmarshal([]byte(out[i:j+1]), &v)
}
