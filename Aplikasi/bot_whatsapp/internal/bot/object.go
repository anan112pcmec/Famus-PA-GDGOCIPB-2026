package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"

	"Murot-pa/bot-whatsapp/internal/cache"
	config_cache "Murot-pa/bot-whatsapp/internal/cache/config"
	users_cache "Murot-pa/bot-whatsapp/internal/cache/users"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
)

var (
	containerMu sync.Mutex
	container   *sqlstore.Container
)

type Bot struct {
	Mutex                sync.RWMutex
	UserId               uuid.UUID
	IdBotSession         uuid.UUID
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

	fmt.Println("WWW, Ini url DB nya:", dbURL)

	sqlstore.PostgresArrayWrapper = pq.Array

	// sqlstore.New dipanggil sekali; kalau gagal, dicoba lagi di pemanggilan berikutnya.
	c, err := sqlstore.New(ctx, "postgres", dbURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create whatsmeow sqlstore container: %w", err)
	}

	container = c
	return container, nil
}

func (b *Bot) AddIdBotSession(id uuid.UUID) int {
	if b == nil {
		log.Printf("[Bot.AddIdBotSession] error: Bot receiver is nil")
		return http.StatusBadRequest
	}
	if id == uuid.Nil {
		log.Printf("[Bot.AddIdBotSession] error: bad request, IdBotSession is nil UUID")
		return http.StatusBadRequest
	}

	b.Mutex.Lock()
	defer b.Mutex.Unlock()

	b.IdBotSession = id
	log.Printf("[Bot.AddIdBotSession] OK: set IdBotSession user_id=%s session_id=%s", b.UserId, id)
	return http.StatusOK
}

func (b *Bot) GetIdBotSession() uuid.UUID {
	if b == nil {
		log.Printf("[Bot.GetIdBotSession] error: Bot receiver is nil")
		return uuid.Nil
	}

	b.Mutex.RLock()
	defer b.Mutex.RUnlock()

	if b.IdBotSession == uuid.Nil {
		log.Printf("[Bot.GetIdBotSession] info: IdBotSession is empty user_id=%s", b.UserId)
		return uuid.Nil
	}

	return b.IdBotSession
}

func (b *Bot) DeleteIdBotSession() int {
	if b == nil {
		log.Printf("[Bot.DeleteIdBotSession] error: Bot receiver is nil")
		return http.StatusBadRequest
	}

	b.Mutex.Lock()
	defer b.Mutex.Unlock()

	if b.IdBotSession == uuid.Nil {
		log.Printf("[Bot.DeleteIdBotSession] error: not found, IdBotSession is empty user_id=%s", b.UserId)
		return http.StatusNotFound
	}

	prevID := b.IdBotSession
	b.IdBotSession = uuid.Nil
	log.Printf("[Bot.DeleteIdBotSession] OK: deleted IdBotSession user_id=%s prev_session_id=%s", b.UserId, prevID)
	return http.StatusOK
}

func NewBot(ctx context.Context, UserID uuid.UUID, c *websocket.Conn) (*Bot, error) {
	if UserID == uuid.Nil {
		return nil, fmt.Errorf("invalid user id: nil")
	}

	delChan := cache.GlobalUsersDataCache.GetDeleteChannel()

	dataUser, status := users_cache.NewUserData(ctx, UserID, delChan, c)
	if status != http.StatusOK {
		fmt.Println("Gagal membuat data user baru")
		_ = c.WriteJSON(websocket_event.NewPairingEvent(websocket_event.FailedPairing, nil))
		return &Bot{}, fmt.Errorf("Gagal membuat data user baru")
	}

	if cache.GlobalUsersDataCache.Add(dataUser) != http.StatusOK {
		fmt.Println("Gagal membuat data user baru")
		_ = c.WriteJSON(websocket_event.NewPairingEvent(websocket_event.FailedPairing, nil))
		return &Bot{}, fmt.Errorf("Gagal memasukan data user data ke dalam cache global")
	}

	return &Bot{
		Mutex:                sync.RWMutex{},
		UserId:               UserID,
		IsUserOnline:         false,
		TextOnlyMessage:      make(chan *QueueTOMMessage, 16),
		TextWithMediaMessage: make(chan *QueueTWMMessage, 16),
		RespondChat:          make(chan *QueueTOMMessage, 16),
		ContactOnlyMessage:   make(chan *QueueTOCContact, 16),
	}, nil
}
