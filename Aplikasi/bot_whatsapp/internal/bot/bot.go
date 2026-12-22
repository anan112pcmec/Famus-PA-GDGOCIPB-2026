package bot

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	"Murot-pa/bot-whatsapp/internal/aimodel"
	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/core"
	"Murot-pa/bot-whatsapp/internal/enums"
	"Murot-pa/bot-whatsapp/internal/gemini"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

const pairingTimeout = 160 * time.Second // batas websocket login WhatsApp

type stopReason int32

const (
	stopNone        stopReason = iota
	stopShutdown               // disconnect saja, sesi tetap PAIRED
	stopCanceled               // pairing batal / gagal -> CANCELED
	stopUnpair                 // logout -> UNPAIRED
	stopUserDeleted            // user dihapus: logout, sesi ikut terhapus di core-api
)

type command struct {
	ctx   context.Context
	fn    func(context.Context, *Bot) error
	reply chan error
}

// Bot = satu goroutine bot_whatsapp (satu per user).
type Bot struct {
	m      *Manager
	userID string

	ctx    context.Context
	cancel context.CancelFunc
	cmds   chan command
	events chan any
	done   chan struct{}
	ready  chan struct{} // tertutup setelah start (pairing / recovery) selesai
	rdyOne sync.Once

	reason    atomic.Int32
	paired    atomic.Bool
	connected atomic.Bool
	stopErr   error // dibaca setelah done tertutup

	// recovery (bot dihidupkan ulang tanpa pairing)
	recovering bool
	device     *store.Device
	session    pg.BotSession

	wa        *whatsmeow.Client
	sessionID string
	pairedAt  atomic.Int64 // unix nano
	scanOnce  sync.Once
	sent      map[string]string // draft_id -> wa_message_id (hanya dari run loop)

	ai          atomic.Pointer[gemini.Client]
	instruction atomic.Pointer[string]
	useMu       sync.Mutex
	usage       map[string]*modelUse
	sem         chan struct{} // batasi pemrosesan pesan paralel

	// Cache goroutine bot
	lastOutgoing atomic.Int64 // pesan keluar terakhir pengguna (status Online/Offline)
	textOnly     buffer       // text_only_message[]
	withMedia    buffer       // text_with_media_message[]
	respond      buffer       // respond_chat[]
	inflight     [3]atomic.Bool
	recentMu     sync.Mutex
	recent       map[string]*entry // cache 15 menit untuk edit / hapus
	sentMu       sync.Mutex
	sentIDs      map[string]time.Time // id pesan yang dikirim bot (is_bot_reply)
	sched        *scheduler
}

func newBot(m *Manager, userID string) *Bot {
	ctx, cancel := context.WithCancel(context.Background())
	b := &Bot{
		m: m, userID: userID, ctx: ctx, cancel: cancel,
		cmds: make(chan command, 16), events: make(chan any, 256),
		done: make(chan struct{}), ready: make(chan struct{}),
		sent: map[string]string{}, usage: map[string]*modelUse{}, sem: make(chan struct{}, 4),
		recent: map[string]*entry{}, sentIDs: map[string]time.Time{},
	}
	b.sched = newScheduler(b)
	return b
}

func (b *Bot) Paired() bool { return b.paired.Load() }

func (b *Bot) markReady() { b.rdyOne.Do(func() { close(b.ready) }) }

func (b *Bot) stop(r stopReason) error {
	b.reason.CompareAndSwap(int32(stopNone), int32(r))
	b.cancel()
	<-b.done
	return b.stopErr
}

// abort: gagal di tengah jalan -> kabari dashboard, sesi dibatalkan.
func (b *Bot) abort(err error) {
	b.fail(err)
	b.reason.CompareAndSwap(int32(stopNone), int32(stopCanceled))
}

// run = alur hidup goroutine bot: start (pairing / recovery) -> layani event & command -> bersih-bersih.
func (b *Bot) run() {
	defer func() {
		b.markReady()
		b.cleanup()
		b.m.remove(b)
		b.cancel()
		close(b.done)
	}()

	var pairTimeout <-chan time.Time
	if b.recovering {
		if err := b.startRecovery(); err != nil {
			log.Printf("recovery %s: %v", b.userID, err)
			b.reason.CompareAndSwap(int32(stopNone), int32(stopShutdown)) // sesi tetap PAIRED
			return
		}
	} else {
		code, err := b.startPairing()
		if err != nil {
			b.abort(err)
			return
		}
		b.m.Notify(b.userID, enums.EventCodePairing, map[string]string{"phase": "PAIRING", "code": code})
		t := time.NewTimer(pairingTimeout)
		defer t.Stop()
		pairTimeout = t.C
	}
	b.markReady()

	tick, gc := time.NewTicker(time.Second), time.NewTicker(time.Minute)
	defer tick.Stop()
	defer gc.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-pairTimeout:
			pairTimeout = nil
			if !b.Paired() {
				b.m.Notify(b.userID, enums.EventCodePairing, map[string]string{"phase": "TIMEOUT"})
				b.reason.CompareAndSwap(int32(stopNone), int32(stopCanceled))
				return
			}
		case evt := <-b.events:
			if !b.handle(evt) {
				return
			}
		case cmd := <-b.cmds:
			if cmd.ctx.Err() != nil {
				continue // pemanggil sudah menyerah
			}
			cmd.reply <- cmd.fn(cmd.ctx, b)
		case <-tick.C:
			b.flushAll()
		case <-gc.C:
			b.gcRecent()
		}
	}
}

// loadData mengambil seluruh data sesi bot ke cache. Mengembalikan nomor telepon.
func (b *Bot) loadData(ctx context.Context, needWebsocket bool) (string, error) {
	notFound := func(err error, code, msg string) error {
		if errors.Is(err, core.ErrNotFound) {
			return enums.NewError(http.StatusNotFound, code, msg)
		}
		return errCoreDown
	}
	c := b.m.Core
	user, err := c.User(ctx, b.userID)
	if err != nil {
		return "", notFound(err, "user_atau_nomor_tidak_ditemukan", "user tidak ditemukan")
	}
	if str(user.PhoneNumber) == "" {
		return "", enums.NewError(http.StatusNotFound, "user_atau_nomor_tidak_ditemukan", "nomor belum diisi")
	}
	settings, err := c.Settings(ctx, b.userID)
	if err != nil {
		return "", notFound(err, "pengaturan_tidak_ditemukan", "pengaturan tidak ditemukan")
	}
	cred, err := c.AICredential(ctx, b.userID)
	if err != nil {
		return "", notFound(err, "gemini_key_tidak_ada", "gemini key belum diisi")
	}
	pref, err := c.ModelPreference(ctx, b.userID)
	if err != nil {
		return "", notFound(err, "model_preference_tidak_ditemukan", "preferensi model belum diisi")
	}
	if err := validPreference(pref); err != nil {
		return "", err
	}
	prompt, err := c.ConstraintPrompt(ctx, b.userID)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return "", errCoreDown
	}
	entities, err := c.ChatEntities(ctx, b.userID)
	if err != nil {
		return "", errCoreDown
	}
	exclusions, err := c.PrivacyExclusions(ctx, b.userID)
	if err != nil {
		return "", errCoreDown
	}
	if needWebsocket && b.m.Cache.Conn(b.userID) == nil {
		return "", enums.NewError(http.StatusNotFound, "websocket_connection_tidak_ada", "koneksi websocket dashboard tidak ada")
	}

	user.PasswordHash = nil // tidak perlu disimpan di bot
	b.m.Cache.Write(b.userID, func(d *cache.UserData) {
		d.Users, d.Settings, d.AICredential, d.ModelPreference, d.ConstraintPrompt = user, settings, cred, pref, prompt
		for _, e := range entities {
			d.ChatEntities[e.ID.String()] = e
		}
		for _, x := range exclusions {
			if x.ID != nil {
				d.PrivacyExclusions[*x.ID] = x
			}
		}
	})
	return *user.PhoneNumber, nil
}

// ValidPreference memeriksa model yang dipilih boleh mengerjakan tugasnya.
func validPreference(p pg.UserModelPreference) error {
	bad := func(msg string) error {
		return enums.NewError(http.StatusUnprocessableEntity, "model_preference_tidak_valid", msg)
	}
	switch {
	case !aimodel.ValidMode(str(p.Mode)):
		return bad("mode harus safe_well_monitoring atau unsafe_realtime_monitoring")
	case !aimodel.Allows(str(p.TextModel), aimodel.AnalyzeText, aimodel.Reply):
		return bad("text_model tidak boleh untuk analisa teks / membalas")
	case !aimodel.Allows(str(p.MediaModel), aimodel.AnalyzeMedia):
		return bad("media_model tidak boleh untuk analisa media")
	case !aimodel.Allows(str(p.SummarizeModel), aimodel.SummarizeAnalyze):
		return bad("summarize_model tidak boleh untuk summarize_analyze")
	}
	return nil
}

func (b *Bot) newClient(device *store.Device) {
	b.wa = whatsmeow.NewClient(device, waLog.Stdout("WA "+b.userID, "INFO", true))
	b.wa.AddEventHandler(func(evt any) {
		switch evt.(type) {
		case *events.QR, *events.PairSuccess, *events.PairError, *events.Connected,
			*events.Disconnected, *events.LoggedOut, *events.Message:
			select {
			case b.events <- evt:
			case <-b.ctx.Done():
			}
		}
	})
}

// startPairing: ambil data, buat sesi PAIRING, minta pairing code.
func (b *Bot) startPairing() (string, error) {
	phone, err := b.loadData(b.ctx, true)
	if err != nil {
		return "", err
	}
	userUUID, err := uuid.Parse(b.userID)
	if err != nil {
		return "", enums.NewError(http.StatusBadRequest, "request_salah", "user_id bukan uuid")
	}
	now, status := time.Now(), enums.SessionPairing
	session, err := b.m.Core.CreateSession(b.ctx, pg.BotSession{
		UserID: userUUID, PhoneNumber: &phone, Status: &status, PairingRequestedAt: &now,
	})
	if err != nil {
		return "", errCoreDown
	}
	b.sessionID = session.ID.String()
	return b.connectAndPair(digits(phone))
}

func (b *Bot) connectAndPair(phone string) (string, error) {
	pairErr := enums.NewError(http.StatusUnprocessableEntity, "pairing_gagal", "pairing WhatsApp gagal")
	b.newClient(b.m.store.NewDevice())
	if err := b.wa.Connect(); err != nil {
		return "", pairErr
	}
	// PairPhone baru boleh dipanggil setelah event QR pertama.
	ready := time.NewTimer(20 * time.Second)
	defer ready.Stop()
	for waiting := true; waiting; {
		select {
		case evt := <-b.events:
			_, isQR := evt.(*events.QR)
			waiting = !isQR
		case <-ready.C:
			return "", pairErr
		case <-b.ctx.Done():
			return "", b.ctx.Err()
		}
	}
	code, err := b.wa.PairPhone(b.ctx, phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
	if err != nil {
		log.Printf("pair phone %s: %v", b.userID, err)
		return "", pairErr
	}
	return code, nil
}

// startRecovery: hidupkan bot dari device whatsmeow yang sudah ada, tanpa pairing.
func (b *Bot) startRecovery() error {
	if _, err := b.loadData(b.ctx, false); err != nil {
		return err
	}
	b.sessionID = b.session.ID.String()
	b.newClient(b.device)
	b.paired.Store(true)
	b.pairedAt.Store(pairedAtOf(b.session).UnixNano())
	if err := b.wa.Connect(); err != nil {
		return err
	}
	return b.setupConnection(false)
}

func pairedAtOf(s pg.BotSession) time.Time {
	if s.PairedAt != nil {
		return *s.PairedAt
	}
	return time.Now()
}

// setupConnection = flow Setup Koneksi. markPaired=false saat recovery (sudah PAIRED).
func (b *Bot) setupConnection(markPaired bool) error {
	ctx := b.ctx
	if markPaired {
		if err := b.m.Core.SetSessionStatus(ctx, b.sessionID, enums.SessionPaired); err != nil {
			return errCoreDown
		}
		b.pairedAt.Store(time.Now().UnixNano())
	}
	b.paired.Store(true)

	var cred pg.UserAICredential
	b.m.Cache.Read(b.userID, func(d *cache.UserData) { cred = d.AICredential })
	err := b.bindAI(ctx, cred)
	switch {
	case err == nil:
	case errors.Is(err, errDecrypt) || b.recovering:
		// dekripsi gagal (atau recovery): bot tetap hidup tanpa AI, dashboard dikabari
		b.m.Notify(b.userID, enums.EventLLMCredential, map[string]string{"status": "DEGRADED"})
		b.composeInstruction()
	default:
		return err // binding gagal: pembuatan bot dibatalkan
	}
	b.sched.start()
	return nil
}

// handle memproses event WhatsApp. false = goroutine bot harus berhenti.
func (b *Bot) handle(evt any) bool {
	switch evt.(type) {
	case *events.PairSuccess:
		if err := b.setupConnection(true); err != nil {
			b.abort(err)
			return false
		}
		b.m.Notify(b.userID, enums.EventCodePairing, map[string]string{"phase": "PAIRED"})
	case *events.PairError:
		b.abort(enums.NewError(http.StatusUnprocessableEntity, "pairing_gagal", "pairing WhatsApp ditolak"))
		return false
	case *events.Connected:
		b.connected.Store(true)
		if b.Paired() {
			b.m.Notify(b.userID, enums.EventSessionStatus, Status{Status: "paired", Connected: true})
			b.scanOnce.Do(func() { go b.scanChats() })
		}
	case *events.Disconnected: // whatsmeow reconnect sendiri
		b.connected.Store(false)
		if b.Paired() {
			b.m.Notify(b.userID, enums.EventSessionStatus, Status{Status: "paired"})
		}
	case *events.LoggedOut: // dicabut dari HP
		b.reason.CompareAndSwap(int32(stopNone), int32(stopUnpair))
		return false
	case *events.Message:
		if b.Paired() {
			b.handleMessage(evt.(*events.Message))
		}
	}
	return true
}

func (b *Bot) fail(err error) {
	var e *enums.Error
	if !errors.As(err, &e) {
		return // dibatalkan lewat context
	}
	b.m.Notify(b.userID, enums.EventCodePairing, map[string]string{
		"phase": "FAILED", "error": e.Code, "message": e.Message,
	})
}

func (b *Bot) cleanup() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	b.cancel() // lepas event handler yang mungkin sedang menunggu
	b.sched.stop()

	reason := stopReason(b.reason.Load())
	if reason == stopNone || reason == stopShutdown { // restart / shutdown: disconnect saja
		if b.wa != nil {
			b.wa.Disconnect()
		}
		return
	}

	localCleaned := true
	if b.wa != nil {
		logoutOK := false
		if b.wa.Store.ID != nil {
			logoutOK = b.wa.Logout(ctx) == nil
		}
		b.wa.Disconnect()
		if !logoutOK && b.wa.Store.ID != nil { // logout ke server gagal: tetap hapus device lokal
			if err := b.wa.Store.Delete(ctx); err != nil {
				localCleaned = false
				log.Printf("hapus device %s: %v", b.userID, err)
			}
		}
	}

	status := enums.SessionUnpaired
	if reason == stopCanceled {
		status = enums.SessionCanceled
	}
	if b.sessionID != "" && reason != stopUserDeleted {
		if err := b.m.Core.SetSessionStatus(ctx, b.sessionID, status); err != nil {
			log.Printf("update sesi %s: %v", b.sessionID, err)
			b.stopErr = errCoreDown
		}
	}
	if status == enums.SessionUnpaired {
		b.m.Notify(b.userID, enums.EventUnpaired, map[string]bool{"local_cleaned": localCleaned})
	}
}

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}
