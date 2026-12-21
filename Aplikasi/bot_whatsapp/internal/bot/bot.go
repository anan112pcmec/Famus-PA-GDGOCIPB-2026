package bot

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"

	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/core"
	"Murot-pa/bot-whatsapp/internal/crypto"
	"Murot-pa/bot-whatsapp/internal/enums"
	"Murot-pa/bot-whatsapp/internal/gemini"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

const pairingTimeout = 160 * time.Second // batas websocket login WhatsApp

type stopReason int32

const (
	stopNone     stopReason = iota
	stopShutdown            // disconnect saja
	stopCanceled            // pairing dibatalkan
	stopUnpair              // logout
)

type command struct {
	ctx   context.Context
	fn    func(context.Context, *Bot) error
	reply chan error
}

// Bot = satu goroutine bot_whatsapp. wa, ai, sessionID, sent hanya disentuh goroutine run().
type Bot struct {
	m      *Manager
	userID string

	ctx    context.Context
	cancel context.CancelFunc
	cmds   chan command
	events chan any
	done   chan struct{}

	reason    atomic.Int32
	paired    atomic.Bool
	connected atomic.Bool
	stopErr   error // dibaca setelah done tertutup

	wa        *whatsmeow.Client
	ai        *gemini.Client
	sessionID string
	sent      map[string]string // draft_id -> wa_message_id (anti kirim dobel)
}

func newBot(m *Manager, userID string) *Bot {
	ctx, cancel := context.WithCancel(context.Background())
	return &Bot{
		m: m, userID: userID, ctx: ctx, cancel: cancel,
		cmds: make(chan command, 16), events: make(chan any, 16), done: make(chan struct{}),
		sent: map[string]string{},
	}
}

func (b *Bot) Paired() bool { return b.paired.Load() }

func (b *Bot) stop(r stopReason) error {
	b.reason.CompareAndSwap(int32(stopNone), int32(r))
	b.cancel()
	<-b.done
	return b.stopErr
}

// run = alur hidup goroutine bot: setup -> pairing -> layani command/event -> bersih-bersih.
func (b *Bot) run() {
	defer func() {
		b.cleanup()
		b.m.remove(b)
		b.cancel()
		close(b.done)
	}()

	code, err := b.setup()
	if err != nil {
		b.fail(err)
		return
	}
	b.m.Notify(b.userID, enums.EventCodePairing, map[string]string{"phase": "PAIRING", "code": code})

	timeout := time.NewTimer(pairingTimeout)
	defer timeout.Stop()

	for {
		select {
		case <-b.ctx.Done():
			return
		case <-timeout.C:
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
		}
	}
}

// setup: ambil data, uji Gemini, buat bot_sessions PAIRING, minta pairing code.
func (b *Bot) setup() (string, error) {
	ctx := b.ctx
	coreErr := func(err error, code, msg string) error {
		if errors.Is(err, core.ErrNotFound) {
			return enums.NewError(http.StatusNotFound, code, msg)
		}
		return errCoreDown
	}

	user, err := b.m.Core.User(ctx, b.userID)
	if err != nil {
		return "", coreErr(err, "user_atau_nomor_tidak_ditemukan", "user tidak ditemukan")
	}
	if user.PhoneNumber == nil || *user.PhoneNumber == "" {
		return "", enums.NewError(http.StatusNotFound, "user_atau_nomor_tidak_ditemukan", "nomor belum diisi")
	}
	cred, err := b.m.Core.AICredential(ctx, b.userID)
	if err != nil {
		return "", coreErr(err, "gemini_key_tidak_ada", "gemini key belum diisi")
	}
	settings, err := b.m.Core.Settings(ctx, b.userID)
	if err != nil {
		return "", coreErr(err, "pengaturan_tidak_ditemukan", "pengaturan tidak ditemukan")
	}
	prompt, err := b.m.Core.ConstraintPrompt(ctx, b.userID)
	if err != nil {
		return "", coreErr(err, "pengaturan_tidak_ditemukan", "constraint prompt tidak ditemukan")
	}
	if err := b.BindGemini(ctx, cred); err != nil {
		b.m.Notify(b.userID, enums.EventLLMCredential, map[string]string{"status": "DEGRADED"})
		return "", err
	}
	b.m.Cache.Write(b.userID, func(d *cache.UserData) {
		user.PasswordHash = nil // tidak perlu disimpan di bot
		d.Users, d.Settings, d.ConstraintPrompt, d.AICredential = user, settings, prompt, cred
	})

	userUUID, err := uuid.Parse(b.userID)
	if err != nil {
		return "", enums.NewError(http.StatusBadRequest, "request_salah", "user_id bukan uuid")
	}
	now, status := time.Now(), enums.SessionPairing
	session, err := b.m.Core.CreateSession(ctx, pg.BotSession{
		UserID: userUUID, PhoneNumber: user.PhoneNumber, Status: &status, PairingRequestedAt: &now,
	})
	if err != nil {
		return "", errCoreDown
	}
	b.sessionID = session.ID.String()

	return b.connectAndPair(*user.PhoneNumber)
}

func (b *Bot) connectAndPair(phone string) (string, error) {
	pairErr := enums.NewError(http.StatusUnprocessableEntity, "pairing_gagal", "pairing WhatsApp gagal")

	b.wa = whatsmeow.NewClient(b.m.store.NewDevice(), waLog.Stdout("WA "+b.userID, "INFO", true))
	b.wa.AddEventHandler(func(evt any) {
		switch evt.(type) {
		case *events.QR, *events.PairSuccess, *events.PairError, *events.Connected, *events.Disconnected, *events.LoggedOut:
			select {
			case b.events <- evt:
			case <-b.ctx.Done():
			}
		}
		// TODO: *events.Message (flow Menerima Pesan).
	})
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

// handle memproses event WhatsApp. false = goroutine bot harus berhenti.
func (b *Bot) handle(evt any) bool {
	switch evt.(type) {
	case *events.PairSuccess:
		// PAIRED baru diset di sini, setelah user benar-benar memasukkan kode.
		if err := b.m.Core.SetSessionStatus(b.ctx, b.sessionID, enums.SessionPaired); err != nil {
			b.fail(errCoreDown)
			b.reason.CompareAndSwap(int32(stopNone), int32(stopUnpair))
			return false
		}
		b.paired.Store(true)
		b.m.Notify(b.userID, enums.EventCodePairing, map[string]string{"phase": "PAIRED"})
	case *events.PairError:
		b.fail(enums.NewError(http.StatusUnprocessableEntity, "pairing_gagal", "pairing WhatsApp ditolak"))
		return false
	case *events.Connected:
		b.connected.Store(true)
		b.m.Notify(b.userID, enums.EventSessionStatus, Status{Status: "paired", Connected: true})
	case *events.Disconnected: // whatsmeow reconnect sendiri
		b.connected.Store(false)
		if b.Paired() {
			b.m.Notify(b.userID, enums.EventSessionStatus, Status{Status: "paired"})
		}
	case *events.LoggedOut: // dicabut dari HP
		b.reason.CompareAndSwap(int32(stopNone), int32(stopUnpair))
		return false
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

	reason := stopReason(b.reason.Load())
	paired := b.Paired()

	// Restart/shutdown pada bot yang sudah paired: disconnect saja.
	if reason == stopShutdown && paired {
		b.wa.Disconnect()
		return
	}

	localCleaned := true
	if b.wa != nil {
		logoutOK := false
		if paired && b.wa.Store.ID != nil {
			logoutOK = b.wa.Logout(ctx) == nil
		}
		b.wa.Disconnect()
		if !logoutOK && b.wa.Store.ID != nil {
			if err := b.wa.Store.Delete(ctx); err != nil {
				localCleaned = false
				log.Printf("hapus device %s: %v", b.userID, err)
			}
		}
	}

	status := enums.SessionCanceled
	if paired || reason == stopUnpair {
		status = enums.SessionUnpaired
	}
	if b.sessionID != "" {
		if err := b.m.Core.SetSessionStatus(ctx, b.sessionID, status); err != nil {
			log.Printf("update sesi %s: %v", b.sessionID, err)
			b.stopErr = errCoreDown
		}
	}
	if status == enums.SessionUnpaired {
		b.m.Notify(b.userID, enums.EventUnpaired, map[string]bool{"local_cleaned": localCleaned})
	}
}

// BindGemini mendekripsi key lalu mengujinya. Client lama dipertahankan kalau gagal.
func (b *Bot) BindGemini(ctx context.Context, cred pg.UserAICredential) error {
	fail := enums.NewError(http.StatusUnprocessableEntity, "key_gagal_didekripsi_atau_ditolak_gemini", "gemini key tidak bisa dipakai")

	userID, err := uuid.Parse(b.userID)
	if err != nil || cred.GeminiAPIKeyEnc == nil {
		return fail
	}
	key, err := crypto.DecryptAPIKey(b.m.cfg.ServerKeyAES, userID, *cred.GeminiAPIKeyEnc)
	if err != nil {
		log.Printf("dekripsi key %s: %v", b.userID, err)
		return fail
	}
	ai := gemini.New(key, b.m.cfg.GeminiModel)
	if err := ai.Ping(ctx); err != nil {
		log.Printf("binding gemini %s: %v", b.userID, err)
		return fail
	}
	b.ai = ai
	return nil
}

// Send mengirim teks (Human-in-the-Loop). Dipanggil lewat Manager.Do.
func (b *Bot) Send(ctx context.Context, draftID, targetJID, text string) (string, error) {
	if id, ok := b.sent[draftID]; ok {
		return id, nil
	}
	if !b.Paired() || !b.wa.IsConnected() {
		return "", enums.NewError(http.StatusConflict, "bot_tidak_tersambung", "bot belum tersambung ke WhatsApp")
	}
	jid, err := types.ParseJID(targetJID)
	if err != nil || jid.User == "" {
		return "", enums.NewError(http.StatusBadRequest, "request_salah", "target_jid tidak valid")
	}
	res, err := b.wa.SendMessage(ctx, jid, &waE2E.Message{Conversation: proto.String(text)})
	if err != nil {
		return "", enums.NewError(http.StatusBadGateway, "kirim_gagal", "pesan gagal dikirim")
	}
	b.sent[draftID] = res.ID
	return res.ID, nil
}
