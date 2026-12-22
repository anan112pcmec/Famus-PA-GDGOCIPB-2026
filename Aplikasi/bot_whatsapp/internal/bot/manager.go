// Package bot mengatur goroutine bot_whatsapp: satu goroutine per user.
package bot

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"

	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/config"
	"Murot-pa/bot-whatsapp/internal/core"
	"Murot-pa/bot-whatsapp/internal/enums"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

var (
	ErrNoBot      = enums.NewError(http.StatusNotFound, "tidak_ada_bot_aktif", "tidak ada bot aktif untuk user ini")
	ErrBotTimeout = enums.NewError(http.StatusGatewayTimeout, "bot_tidak_menjawab", "bot tidak menjawab")
	errCoreDown   = enums.NewError(http.StatusBadGateway, "core_api_tidak_bisa_dihubungi", "core-api tidak bisa dihubungi")
	errRecovery   = enums.NewError(http.StatusUnprocessableEntity, "gagal_menghidupkan_bot", "bot gagal dihidupkan kembali")
)

type Manager struct {
	Cache *cache.Store
	Core  *core.Client
	cfg   config.Config
	store *sqlstore.Container

	pairMu sync.Mutex // pairing / unpair / recovery diproses satu per satu
	mu     sync.Mutex
	bots   map[string]*Bot // goroutine bot yang hidup
}

func NewManager(cfg config.Config, store *sqlstore.Container, coreClient *core.Client, c *cache.Store) *Manager {
	return &Manager{Cache: c, Core: coreClient, cfg: cfg, store: store, bots: map[string]*Bot{}}
}

// Notify mengirim event ke dashboard kalau sedang tersambung.
func (m *Manager) Notify(userID string, event enums.AppEvent, payload any) {
	if conn := m.Cache.Conn(userID); conn != nil {
		if err := conn.Send(enums.WsFromApplicationRequest{Event: event, Payload: payload}); err != nil {
			log.Printf("ws kirim ke %s gagal: %v", userID, err)
		}
	}
}

func (m *Manager) get(userID string) *Bot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.bots[userID]
}

func (m *Manager) remove(b *Bot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.bots[b.userID] == b {
		delete(m.bots, b.userID)
		m.Cache.ClearBotData(b.userID)
	}
}

func (m *Manager) spawn(b *Bot) {
	m.mu.Lock()
	m.bots[b.userID] = b
	m.mu.Unlock()
	go b.run()
}

// Pair memulai goroutine bot baru. Hasilnya dikirim lewat event CODE_PAIRING.
func (m *Manager) Pair(userID string) error {
	m.pairMu.Lock()
	defer m.pairMu.Unlock()

	if old := m.get(userID); old != nil {
		if old.Paired() {
			return enums.NewError(http.StatusConflict, "bot_sudah_paired", "bot sudah paired")
		}
		old.stop(stopCanceled) // pairing lama dibatalkan
	}
	m.spawn(newBot(m, userID))
	return nil
}

// CancelPairing: dashboard putus saat pairing berjalan -> batalkan konteks pembuatan bot.
func (m *Manager) CancelPairing(userID string) {
	m.pairMu.Lock()
	defer m.pairMu.Unlock()
	if b := m.get(userID); b != nil && !b.Paired() {
		b.stop(stopCanceled)
	}
}

// Unpair logout dari WhatsApp, hentikan goroutine, tandai sesi UNPAIRED.
// Tanpa bot aktif: status sesi tetap disinkronkan, lalu balas ErrNoBot.
func (m *Manager) Unpair(ctx context.Context, userID string) error {
	m.pairMu.Lock()
	defer m.pairMu.Unlock()

	if b := m.get(userID); b != nil {
		return b.stop(stopUnpair)
	}
	s, err := m.Core.LatestSession(ctx, userID)
	switch {
	case errors.Is(err, core.ErrNotFound):
		return ErrNoBot
	case err != nil:
		return errCoreDown
	}
	if s.Status != nil && (*s.Status == enums.SessionPaired || *s.Status == enums.SessionPairing) {
		if err := m.Core.SetSessionStatus(ctx, s.ID.String(), enums.SessionUnpaired); err != nil {
			return errCoreDown
		}
	}
	return ErrNoBot
}

// DeleteUser: user dihapus di tengah sesi. Sesi di core-api ikut terhapus, jadi tidak di-update.
func (m *Manager) DeleteUser(userID string) error {
	m.pairMu.Lock()
	defer m.pairMu.Unlock()
	b := m.get(userID)
	if b == nil {
		return ErrNoBot
	}
	return b.stop(stopUserDeleted)
}

type Status struct {
	Status    string `json:"status"` // belum_pairing | sedang_pairing | paired
	Connected bool   `json:"connected"`
}

// Status = flow Try-Session. PAIRED di database tapi goroutine mati -> recovery dulu.
func (m *Manager) Status(ctx context.Context, userID string) (Status, error) {
	if b := m.get(userID); b != nil {
		if b.Paired() {
			return Status{Status: "paired", Connected: b.connected.Load()}, nil
		}
		return Status{Status: "sedang_pairing"}, nil
	}
	s, err := m.Core.LatestSession(ctx, userID)
	switch {
	case errors.Is(err, core.ErrNotFound):
		return Status{Status: "belum_pairing"}, nil
	case err != nil:
		return Status{}, errCoreDown
	}
	if s.Status == nil || *s.Status != enums.SessionPaired {
		return Status{Status: "belum_pairing"}, nil
	}
	if err := m.Recover(ctx, s); err != nil {
		if errors.Is(err, errDeviceMissing) {
			return Status{Status: "belum_pairing"}, nil // sesi sudah ditandai UNPAIRED
		}
		return Status{}, errRecovery
	}
	if b := m.get(userID); b != nil {
		return Status{Status: "paired", Connected: b.connected.Load()}, nil
	}
	return Status{}, errRecovery
}

var errDeviceMissing = errors.New("device whatsmeow tidak ditemukan")

func (m *Manager) findDevice(ctx context.Context, phone string) (*store.Device, error) {
	devs, err := m.store.GetAllDevices(ctx)
	if err != nil {
		return nil, err
	}
	for _, d := range devs {
		if d.ID != nil && d.ID.User == phone {
			return d, nil
		}
	}
	return nil, nil
}

// Recover menghidupkan bot dari sesi PAIRED tanpa pairing. Device hilang -> sesi jadi UNPAIRED.
func (m *Manager) Recover(ctx context.Context, s pg.BotSession) error {
	m.pairMu.Lock()
	defer m.pairMu.Unlock()

	userID := s.UserID.String()
	if m.get(userID) != nil {
		return nil
	}
	dev, err := m.findDevice(ctx, digits(str(s.PhoneNumber)))
	if err != nil {
		return err
	}
	if dev == nil {
		if err := m.Core.SetSessionStatus(ctx, s.ID.String(), enums.SessionUnpaired); err != nil {
			return errCoreDown
		}
		return errDeviceMissing
	}
	b := newBot(m, userID)
	b.recovering, b.session, b.device = true, s, dev
	m.spawn(b)

	select {
	case <-b.ready:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case <-b.done:
		return errors.New("recovery gagal")
	default:
		return nil
	}
}

// RecoverAll = flow Pemulihan Sesi saat aplikasi menyala. Core-api belum hidup -> ulangi berkala.
func (m *Manager) RecoverAll(ctx context.Context) {
	for {
		err := m.recoverOnce(ctx)
		if err == nil || ctx.Err() != nil {
			return
		}
		log.Printf("recovery: %v, coba lagi 10 detik", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
	}
}

func (m *Manager) recoverOnce(ctx context.Context) error {
	paired, err := m.Core.SessionsByStatus(ctx, enums.SessionPaired)
	if err != nil {
		return err
	}
	pairedPhones := map[string]bool{}
	for _, s := range paired {
		pairedPhones[digits(str(s.PhoneNumber))] = true
		if err := m.Recover(ctx, s); err != nil && !errors.Is(err, errDeviceMissing) {
			log.Printf("recovery %s: %v", s.UserID, err)
		}
	}
	// PAIRING yang tertinggal (aplikasi mati di tengah pairing): CANCELED + hapus device setengah jadi.
	pairing, err := m.Core.SessionsByStatus(ctx, enums.SessionPairing)
	if err != nil {
		return err
	}
	for _, s := range pairing {
		if m.get(s.UserID.String()) != nil {
			continue
		}
		if err := m.Core.SetSessionStatus(ctx, s.ID.String(), enums.SessionCanceled); err != nil {
			return err
		}
		phone := digits(str(s.PhoneNumber))
		if pairedPhones[phone] {
			continue // nomor yang sama masih dipakai sesi PAIRED
		}
		if dev, err := m.findDevice(ctx, phone); err == nil && dev != nil {
			if err := dev.Delete(ctx); err != nil {
				log.Printf("hapus device setengah jadi %s: %v", s.UserID, err)
			}
		}
	}
	return nil
}

// Do menjalankan fn di dalam goroutine bot milik user dan menunggu hasilnya.
func (m *Manager) Do(ctx context.Context, userID string, fn func(context.Context, *Bot) error) error {
	b := m.get(userID)
	if b == nil {
		return ErrNoBot
	}
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()

	cmd := command{ctx: ctx, fn: fn, reply: make(chan error, 1)}
	select {
	case b.cmds <- cmd:
	case <-b.done:
		return ErrNoBot
	case <-ctx.Done():
		return ErrBotTimeout
	}
	select {
	case err := <-cmd.reply:
		return err
	case <-b.done:
		return ErrNoBot
	case <-ctx.Done():
		return ErrBotTimeout
	}
}

// Shutdown: DISCONNECT saja, tanpa logout. Status sesi tetap PAIRED.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	bots := make([]*Bot, 0, len(m.bots))
	for _, b := range m.bots {
		bots = append(bots, b)
	}
	m.mu.Unlock()
	for _, b := range bots {
		b.stop(stopShutdown)
	}
}

// ValidPreference dipakai handler HTTP.
func ValidPreference(p pg.UserModelPreference) error { return validPreference(p) }

// ComposeInstruction menyusun ulang skill setelah constraint prompt berubah (dipanggil di goroutine bot).
func (b *Bot) ComposeInstruction() { b.composeInstruction() }

// BindAI = flow Mengubah Gemini API KEY.
func (b *Bot) BindAI(ctx context.Context, cred pg.UserAICredential) error {
	if err := b.bindAI(ctx, cred); err != nil {
		return errBindFailed
	}
	return nil
}

// Scheduler dipakai handler PUT/PATCH/DELETE /scheduled-chats (dipanggil di goroutine bot).
func (b *Bot) ScheduleUpsert(sc pg.ScheduledChat) { b.sched.upsert(sc) }
func (b *Bot) ScheduleRemove(id string)           { b.sched.remove(id) }
