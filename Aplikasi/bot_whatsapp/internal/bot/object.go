package bot

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"

	"Murot-pa/bot-whatsapp/internal/cache"
	config_cache "Murot-pa/bot-whatsapp/internal/cache/config"
)

var (
	containerMu sync.Mutex
	container   *sqlstore.Container
)

type Bot struct {
	Mutex                sync.RWMutex
	UserId               uuid.UUID
	IsUserOnline         bool
	Client               *whatsmeow.Client
	TOMReferenceRN       *QueueTOMMessage
	TextOnlyMessage      chan *QueueTOMMessage
	TWMReferenceRN       *QueueTWMMessage
	TextWithMediaMessage chan *QueueTWMMessage
	RCReferenceRN        *QueueTOMMessage
	RespondChat          chan *QueueTOMMessage
}

func getContainer(ctx context.Context) (*sqlstore.Container, error) {
	containerMu.Lock()
	defer containerMu.Unlock()

	if container != nil {
		return container, nil
	}

	dbURL := strings.TrimSpace(config_cache.PostgresDBUrl)
	if dbURL == "" {
		return nil, fmt.Errorf("postgres db url is empty")
	}

	// sqlstore.New dipanggil sekali; kalau gagal, dicoba lagi di pemanggilan berikutnya.
	c, err := sqlstore.New(ctx, "postgres", dbURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create whatsmeow sqlstore container: %w", err)
	}
	if err := c.Upgrade(ctx); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("failed to upgrade whatsmeow sqlstore schema: %w", err)
	}

	container = c
	return container, nil
}

func NewBot(ctx context.Context, UserID uuid.UUID) (*Bot, error) {
	if UserID == uuid.Nil {
		return nil, fmt.Errorf("invalid user id: nil")
	}

	c, err := getContainer(ctx)
	if err != nil {
		return nil, err
	}

	bot := &Bot{
		UserId:               UserID,
		Client:               whatsmeow.NewClient(c.NewDevice(), nil),
		TextOnlyMessage:      make(chan *QueueTOMMessage, 16),
		TextWithMediaMessage: make(chan *QueueTWMMessage, 16),
		RespondChat:          make(chan *QueueTOMMessage, 16),
	}

	// Terpanggil kalau perangkat dilepas dari HP.
	// whatsmeow sendiri yang menghapus data sesinya di database.
	bot.Client.AddEventHandler(func(evt any) {
		if _, ok := evt.(*events.LoggedOut); ok {
			bot.clearQueues()
		}
	})

	return bot, nil
}

// Run menyambungkan bot dan mengembalikan kode pairing.
func (b *Bot) Run(ctx context.Context) (string, error) {
	ud, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if status != http.StatusOK || ud == nil {
		return "", fmt.Errorf("user data not found in cache (status=%d)", status)
	}

	ud.Mutex.RLock()
	var phone string
	if ud.Users != nil && ud.Users.PhoneNumber != nil {
		phone = *ud.Users.PhoneNumber
	}
	ud.Mutex.RUnlock()

	phone = strings.NewReplacer("+", "", " ", "", "-", "").Replace(strings.TrimSpace(phone))
	if phone == "" {
		return "", fmt.Errorf("phone number is empty")
	}

	if err := b.Client.Connect(); err != nil {
		return "", fmt.Errorf("failed to connect whatsmeow client: %w", err)
	}

	code, err := b.Client.PairPhone(ctx, phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
	if err != nil {
		b.Client.Disconnect()
		return "", fmt.Errorf("failed to generate pairing code: %w", err)
	}
	return code, nil
}

// Unpair melepas perangkat dan menghapus seluruh data sesinya.
func (b *Bot) Unpair(ctx context.Context) error {
	defer b.clearQueues()

	if b.Client.Store.ID == nil { // belum pernah berhasil pairing
		b.Client.Disconnect()
		return nil
	}

	if err := b.Client.Logout(ctx); err != nil {
		// Gagal lapor ke WhatsApp (misalnya offline): tetap hapus data lokal.
		b.Client.Disconnect()
		if delErr := b.Client.Store.Delete(ctx); delErr != nil {
			return fmt.Errorf("gagal hapus sesi: %w", delErr)
		}
		return fmt.Errorf("sesi lokal terhapus, tapi gagal unpair di server: %w", err)
	}
	return nil
}

// clearQueues membuang pesan yang masih antre di memori.
func (b *Bot) clearQueues() {
	b.Mutex.Lock()
	defer b.Mutex.Unlock()

	b.TOMReferenceRN, b.TWMReferenceRN, b.RCReferenceRN = nil, nil, nil

	for {
		select {
		case <-b.TextOnlyMessage:
		case <-b.TextWithMediaMessage:
		case <-b.RespondChat:
		default:
			return
		}
	}
}
