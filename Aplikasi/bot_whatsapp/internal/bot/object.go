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

	"Murot-pa/bot-whatsapp/internal/cache"
	config_cache "Murot-pa/bot-whatsapp/internal/cache/config"
	users_cache "Murot-pa/bot-whatsapp/internal/cache/users"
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
	TOCReferenceRN       *QueueTOCContact
	ContactOnlyMessage   chan *QueueTOCContact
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

	dataUser, status := users_cache.NewUserData(ctx, UserID, cache.GlobalUsersDataCache.GetDeleteChannel())
	if status != http.StatusOK {
		return &Bot{}, fmt.Errorf("Gagal membuat data user baru")
	}

	if cache.GlobalUsersDataCache.Add(dataUser) != http.StatusOK {
		return &Bot{}, fmt.Errorf("Gagal memasukan data user data ke dalam cache global")
	}

	return &Bot{
		Mutex:                sync.RWMutex{},
		UserId:               UserID,
		IsUserOnline:         true,
		TextOnlyMessage:      make(chan *QueueTOMMessage, 16),
		TextWithMediaMessage: make(chan *QueueTWMMessage, 16),
		RespondChat:          make(chan *QueueTOMMessage, 16),
		ContactOnlyMessage:   make(chan *QueueTOCContact, 16),
	}, nil
}
