// Package bot mengatur goroutine bot_whatsapp: satu goroutine per user.
package bot

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/store/sqlstore"

	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/config"
	"Murot-pa/bot-whatsapp/internal/core"
	"Murot-pa/bot-whatsapp/internal/enums"
)

var (
	ErrNoBot      = enums.NewError(http.StatusNotFound, "tidak_ada_bot_aktif", "tidak ada bot aktif untuk user ini")
	ErrBotTimeout = enums.NewError(http.StatusGatewayTimeout, "bot_tidak_menjawab", "bot tidak menjawab")
	errCoreDown   = enums.NewError(http.StatusBadGateway, "core_api_tidak_bisa_dihubungi", "core-api tidak bisa dihubungi")
)

type Manager struct {
	Cache *cache.Store
	Core  *core.Client
	cfg   config.Config
	store *sqlstore.Container

	pairMu sync.Mutex // pairing / unpair diproses satu per satu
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

	b := newBot(m, userID)
	m.mu.Lock()
	m.bots[userID] = b
	m.mu.Unlock()
	go b.run()
	return nil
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

type Status struct {
	Status    string `json:"status"` // belum_pairing | sedang_pairing | paired | paired_tidak_aktif
	Connected bool   `json:"connected"`
}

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
	// Belum ada recovery: PAIRED di database tapi goroutine mati.
	if s.Status != nil && *s.Status == enums.SessionPaired {
		return Status{Status: "paired_tidak_aktif"}, nil
	}
	return Status{Status: "belum_pairing"}, nil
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

// Shutdown: DISCONNECT saja, tanpa logout.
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
