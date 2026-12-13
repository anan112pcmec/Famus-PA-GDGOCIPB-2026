// Package whatsapp membungkus whatsmeow: koneksi, pairing code, dan event pesan.
package whatsapp

import (
	"context"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" untuk sqlstore whatsmeow
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// MessageHandler dipanggil setiap ada pesan masuk (sudah di-parse oleh whatsmeow).
type MessageHandler func(ctx context.Context, evt *events.Message)

type Client struct {
	wa        *whatsmeow.Client
	onMessage MessageHandler
	log       waLog.Logger
}

// New menyiapkan client. Belum connect — panggil Start().
// TODO: saat multi-user, buat satu client per user (device store terpisah).
func New(ctx context.Context, dsn string, onMessage MessageHandler) (*Client, error) {
	dbLog := waLog.Stdout("Database", "INFO", true)
	container, err := sqlstore.New(ctx, "pgx", dsn, dbLog)
	if err != nil {
		return nil, fmt.Errorf("init whatsmeow store: %w", err)
	}

	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("get device: %w", err)
	}

	log := waLog.Stdout("Client", "INFO", true)
	c := &Client{
		wa:        whatsmeow.NewClient(device, log),
		onMessage: onMessage,
		log:       log,
	}
	c.wa.AddEventHandler(c.handleEvent)
	return c, nil
}

// Start menyambung ulang kalau device sudah pernah pairing. Kalau belum, tidak melakukan apa-apa.
func (c *Client) Start() error {
	if !c.IsPaired() {
		c.log.Infof("device belum pairing, menunggu request pairing dari dashboard")
		return nil
	}
	return c.wa.Connect()
}

// Pair menghasilkan pairing code 8 karakter untuk nomor `phone` (format internasional tanpa +, mis. 628123456789).
// User memasukkan kode ini di WhatsApp > Perangkat tertaut > Tautkan dengan nomor telepon.
func (c *Client) Pair(ctx context.Context, phone string) (string, error) {
	if c.IsPaired() {
		return "", fmt.Errorf("sudah pairing")
	}
	// PairPhone mengharuskan client sudah connect.
	if !c.wa.IsConnected() {
		if err := c.wa.Connect(); err != nil {
			return "", fmt.Errorf("connect: %w", err)
		}
	}
	return c.wa.PairPhone(ctx, phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
}

// Unpair memutus pairing (logout dari perangkat tertaut).
func (c *Client) Unpair(ctx context.Context) error {
	return c.wa.Logout(ctx)
}

func (c *Client) IsPaired() bool    { return c.wa.Store.ID != nil }
func (c *Client) IsConnected() bool { return c.wa.IsConnected() }
func (c *Client) Close()            { c.wa.Disconnect() }

func (c *Client) handleEvent(evt any) {
	switch v := evt.(type) {
	case *events.Message:
		if c.onMessage != nil {
			c.onMessage(context.Background(), v)
		}
	case *events.Connected:
		c.log.Infof("connected")
	case *events.PairSuccess:
		c.log.Infof("pairing berhasil: %s", v.ID)
	case *events.LoggedOut:
		c.log.Warnf("logged out")
	}
}
