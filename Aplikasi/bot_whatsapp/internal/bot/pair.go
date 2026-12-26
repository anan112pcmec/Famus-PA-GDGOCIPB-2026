package bot

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"

	"Murot-pa/bot-whatsapp/internal/cache"
	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) Pair(ctx context.Context, phoneNumber string) error {
	if b.Client == nil {
		c, err := getContainer(ctx)
		if err != nil {
			return err
		}

		b.Client = whatsmeow.NewClient(c.NewDevice(), nil)

		b.Client.AddEventHandler(func(evt any) {
			if _, ok := evt.(*events.LoggedOut); ok {
				b.clearQueues()
			}
		})
	}

	// Ini sinyal penanda kalau proses pairing di whatsmeow sudah selesai,
	// pakai sync.Once biar aman walau sinyal selesai dipicu lebih dari sekali.
	pairedDone := make(chan struct{}, 1)
	var once sync.Once
	markPaired := func() {
		once.Do(func() {
			close(pairedDone)
		})
	}

	u, stat := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if stat != http.StatusOK || u == nil {
		return fmt.Errorf("gagal mendapatkan data pengguna")
	}

	userData := u.GetUsers()
	targetPhone := phoneNumber
	if targetPhone == "" && userData.PhoneNumber != nil {
		targetPhone = *userData.PhoneNumber
	}
	if targetPhone == "" {
		return fmt.Errorf("nomor telepon wajib diisi untuk pairing code")
	}

	pairingStatus := models_enums.BotPairing
	requestedAt := time.Now()
	reqPair := pg_models.BotSession{
		UserID:             b.UserId,
		PhoneNumber:        &targetPhone,
		Status:             &pairingStatus,
		PairingRequestedAt: &requestedAt,
	}

	if reqPair.Post(ctx) != http.StatusOK {
		return fmt.Errorf("gagal memperbarui state data bot session ke database")
	}

	// Terima BotSession by value agar payload patch terisolasi dan tidak mutasi reqPair di luar,
	// serta pakai context terpisah dari cancel induk agar Patch BotUnpaired tetap bisa jalan.
	markUnpaired := func(session pg_models.BotSession) {
		patchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()

		endedAt := time.Now()
		unpaired := models_enums.BotUnpaired
		session.Status = &unpaired
		session.EndedAt = &endedAt

		if session.Patch(patchCtx) != http.StatusOK {
			fmt.Println("Butuh penanganan serius: patch status BotUnpaired ke core-api gagal")
		}
	}

	if u.Websocket != nil {
		_ = u.Websocket.WriteJSON(websocket_event.NewPairingEvent(websocket_event.Pairing, nil))
	}

	// Ini buka koneksi socket ke WhatsApp; wajib dipanggil sebelum minta pairing code.
	if err := b.Client.Connect(); err != nil {
		markUnpaired(reqPair)
		return fmt.Errorf("gagal menghubungkan client whatsapp: %w", err)
	}

	// Kalau sesi sudah ada di store, langsung tandai paired tanpa minta kode baru.
	if b.Client.Store != nil && b.Client.Store.ID != nil {
		markPaired()
	} else {
		// Ini minta pairing code 8 digit ke whatsmeow pakai nomor HP kalau belum login.
		pairingCode, err := b.Client.PairPhone(
			ctx,
			targetPhone,
			true,
			whatsmeow.PairClientChrome,
			"Chrome (Linux)",
		)
		if err != nil {
			markUnpaired(reqPair)
			return fmt.Errorf("gagal meminta pairing code: %w", err)
		}

		if u.Websocket != nil {
			_ = u.Websocket.WriteJSON(websocket_event.NewPairingEvent(websocket_event.Code, &pairingCode))
		}
	}

	// 1. Menunggu pairing selesai sambil tetap peka kalau ctx di-cancel dari luar.
	select {
	case <-ctx.Done():
		markUnpaired(reqPair)
		return fmt.Errorf("pairing dibatalkan: %w", ctx.Err())
	case <-pairedDone:
	}

	// 2. Update status ke paired di core-api.
	pairedStatus := models_enums.BotPaired
	pairedAt := time.Now()
	reqPair.Status = &pairedStatus
	reqPair.PairedAt = &pairedAt

	if reqPair.Patch(ctx) != http.StatusOK {
		markUnpaired(reqPair)
		return fmt.Errorf("gagal memperbarui state data bot session paired ke database")
	}

	if u.Websocket != nil {
		_ = u.Websocket.WriteJSON(websocket_event.NewPairingEvent(websocket_event.Paired, nil))
	}

	b.Run(ctx)

	return nil
}

// Unpair melepas perangkat dan menghapus seluruh data sesinya secara aman.
// // Unpair melepas perangkat dan menghapus seluruh data sesinya secara aman
// menggunakan context sendiri agar tetap berjalan meski context induk sudah di-cancel.
func (b *Bot) Unpair() error {
	if b == nil {
		return nil
	}
	defer b.clearQueues()

	if b.Client == nil {
		return nil
	}

	if b.Client.Store == nil || b.Client.Store.ID == nil {
		b.Client.Disconnect()
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := b.Client.Logout(ctx); err != nil {
		// Gagal lapor ke WhatsApp (misalnya offline/timeout): putuskan koneksi dan hapus data lokal.
		b.Client.Disconnect()
		if delErr := b.Client.Store.Delete(ctx); delErr != nil {
			return fmt.Errorf("gagal hapus sesi: %w", delErr)
		}
		return fmt.Errorf("sesi lokal terhapus, tapi gagal unpair di server: %w", err)
	}

	b.Client.Disconnect()
	return nil
}
