package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"

	"Murot-pa/bot-whatsapp/internal/cache"
	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) Pair(ctx context.Context) error {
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

	pairingStatus := models_enums.BotPairing
	requestedAt := time.Now()
	reqPair := pg_models.BotSession{
		UserID:             b.UserId,
		PhoneNumber:        userData.PhoneNumber,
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
			*userData.PhoneNumber,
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

	return nil
}

// Repair membekukan worker bot lewat b.Mutex.Lock(), menghapus sesi WhatsApp lama
// (tanpa menyentuh queue atau menghentikan background worker), melakukan pairing
// ulang ke nomor baru, lalu melepas lock agar seluruh worker lanjut berjalan.
func (b *Bot) Repair(ctx context.Context, phoneNumber string) error {
	if b == nil {
		return fmt.Errorf("bot belum diinisialisasi")
	}
	if ctx == nil {
		return fmt.Errorf("context tidak boleh nil")
	}

	u, stat := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if stat != http.StatusOK || u == nil {
		return fmt.Errorf("gagal mendapatkan data pengguna")
	}

	// Validasi nomor dulu sebelum mengunci b.Mutex dan menghapus sesi lama.
	// Baca langsung di bawah u.Mutex.RLock() supaya aman kalau u.Users nil.
	targetPhone := strings.TrimSpace(phoneNumber)
	if targetPhone == "" {
		u.Mutex.RLock()
		if u.Users != nil && u.Users.PhoneNumber != nil {
			targetPhone = strings.TrimSpace(*u.Users.PhoneNumber)
		}
		u.Mutex.RUnlock()
	}
	if targetPhone == "" {
		return fmt.Errorf("nomor telepon wajib diisi untuk pairing code")
	}

	sendPairingEvent := func(status string, code *string) {
		u.Mutex.RLock()
		ws := u.Websocket
		u.Mutex.RUnlock()
		if ws == nil {
			return
		}
		evt := websocket_event.NewPairingEvent(status, code)
		if evt == nil {
			return
		}
		_ = ws.WriteJSON(evt)
	}

	// Freeze seluruh worker yang mengambil b.Mutex.RLock() sampai Repair selesai.
	// Lock order selalu b.Mutex -> u.Mutex agar tidak deadlock dengan UserData.
	b.Mutex.Lock()
	defer b.Mutex.Unlock()

	sendPairingEvent(websocket_event.Unpairing, nil)

	// 1. Hapus sesi pairing sebelumnya (tanpa clearQueues & tanpa reset *ReferenceRN).
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)

	endedAt := time.Now()
	unpairedStatus := models_enums.BotUnpaired
	oldSession := pg_models.BotSession{
		UserID:  b.UserId,
		Status:  &unpairedStatus,
		EndedAt: &endedAt,
	}
	// Jika pg_models.BotSession sudah punya method Delete(ctx),
	// ganti blok Patch ini dengan pemanggilan Delete tersebut.
	if oldSession.Patch(cleanupCtx) != http.StatusOK {
		log.Println("Repair: gagal memperbarui status BotSession lama menjadi unpaired ke core-api")
	}

	if b.Client != nil {
		b.Client.RemoveEventHandlers()
		if b.Client.Store != nil && b.Client.Store.ID != nil {
			if err := b.Client.Logout(cleanupCtx); err != nil {
				log.Printf("Repair: gagal logout ke server WhatsApp (%v), lanjut hapus sesi di db lokal", err)
				b.Client.Disconnect()
				if delErr := b.Client.Store.Delete(cleanupCtx); delErr != nil {
					b.Client = nil
					cancel()
					sendPairingEvent(websocket_event.Unpaired, nil)
					return fmt.Errorf("gagal menghapus sesi lama di db whatsmeow: %w", delErr)
				}
			}
		}
		b.Client.Disconnect()
		b.Client = nil
	}
	cancel()

	// 2. Buat client & device store baru untuk pairing ulang.
	c, err := getContainer(ctx)
	if err != nil {
		sendPairingEvent(websocket_event.Unpaired, nil)
		return err
	}

	newClient := whatsmeow.NewClient(c.NewDevice(), nil)
	b.Client = newClient

	// Rollback otomatis (LIFO): jalan SEBELUM defer b.Mutex.Unlock() jika step 3-5 gagal.
	pairedCommitted := false
	defer func() {
		if pairedCommitted {
			return
		}
		cleanCtx, cleanCancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cleanCancel()

		newClient.RemoveEventHandlers()
		if newClient.Store != nil && newClient.Store.ID != nil {
			if err := newClient.Logout(cleanCtx); err != nil {
				newClient.Disconnect()
				_ = newClient.Store.Delete(cleanCtx)
			}
		}
		newClient.Disconnect()
		if b.Client == newClient {
			b.Client = nil
		}
	}()

	pairedDone := make(chan struct{}, 1)
	pairSuccess := make(chan struct{})
	pairErrCh := make(chan error, 1)
	var once sync.Once
	var successOnce sync.Once

	markPaired := func() {
		once.Do(func() {
			close(pairedDone)
		})
	}

	// Pasang ulang handler persistent milik bot pada client baru.
	// Kalau ada handler pesan/contact lain yang biasanya dipasang di Pair/Run,
	// daftarkan ulang juga di sini.
	newClient.AddEventHandler(func(evt any) {
		if _, ok := evt.(*events.LoggedOut); ok {
			b.clearQueues()
		}
	})

	pairHandlerID := newClient.AddEventHandler(func(evt any) {
		switch e := evt.(type) {
		case *events.PairSuccess:
			successOnce.Do(func() {
				close(pairSuccess)
			})
		case *events.Connected:
			select {
			case <-pairSuccess:
				markPaired()
			default:
			}
		case *events.PairError:
			select {
			case pairErrCh <- fmt.Errorf("pairing gagal di sisi client: %w", e.Error):
			default:
			}
		}
	})

	// 3. Simpan sesi pairing baru ke core-api.
	pairingStatus := models_enums.BotPairing
	requestedAt := time.Now()
	reqPair := pg_models.BotSession{
		UserID:             b.UserId,
		PhoneNumber:        &targetPhone,
		Status:             &pairingStatus,
		PairingRequestedAt: &requestedAt,
	}

	if reqPair.Post(ctx) != http.StatusOK {
		sendPairingEvent(websocket_event.Unpaired, nil)
		return fmt.Errorf("gagal memperbarui state data bot session ke database")
	}

	markUnpaired := func(session pg_models.BotSession) {
		patchCtx, patchCancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer patchCancel()

		failEndedAt := time.Now()
		unpaired := models_enums.BotUnpaired
		session.Status = &unpaired
		session.EndedAt = &failEndedAt

		if session.Patch(patchCtx) != http.StatusOK {
			fmt.Println("Butuh penanganan serius: patch status BotUnpaired ke core-api gagal")
		}
		sendPairingEvent(websocket_event.Unpaired, nil)
	}

	sendPairingEvent(websocket_event.Pairing, nil)

	if err := newClient.Connect(); err != nil {
		markUnpaired(reqPair)
		return fmt.Errorf("gagal menghubungkan client whatsapp: %w", err)
	}

	pairingCode, err := newClient.PairPhone(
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

	sendPairingEvent(websocket_event.Code, &pairingCode)

	// 4. Tunggu pairing selesai (PairSuccess -> Connected).
	select {
	case <-ctx.Done():
		markUnpaired(reqPair)
		return fmt.Errorf("pairing dibatalkan: %w", ctx.Err())
	case pairErr := <-pairErrCh:
		markUnpaired(reqPair)
		return pairErr
	case <-pairedDone:
	}

	newClient.RemoveEventHandler(pairHandlerID)

	// 5. Update status paired di core-api & sinkronkan nomor baru ke cache.
	pairedStatus := models_enums.BotPaired
	pairedAt := time.Now()
	reqPair.Status = &pairedStatus
	reqPair.PairedAt = &pairedAt

	if reqPair.Patch(ctx) != http.StatusOK {
		markUnpaired(reqPair)
		return fmt.Errorf("gagal memperbarui state data bot session paired ke database")
	}

	// Update langsung di bawah u.Mutex (jangan panggil u.UpdateUsers agar tidak
	// memicu ulang channel PhoneNumberChanged).
	u.Mutex.Lock()
	if u.Users != nil {
		phoneCopy := targetPhone
		u.Users.PhoneNumber = &phoneCopy
	}
	u.Mutex.Unlock()

	pairedCommitted = true
	sendPairingEvent(websocket_event.Paired, nil)

	// Tidak memanggil b.Run(ctx): semua goroutine background & isi queue tetap hidup
	// dan otomatis lanjut begitu defer b.Mutex.Unlock() lepas.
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

	// Update status BotSession ke core-api
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	endedAt := time.Now()
	unpairedStatus := models_enums.BotUnpaired
	session := pg_models.BotSession{
		UserID:  b.UserId,
		Status:  &unpairedStatus,
		EndedAt: &endedAt,
	}
	if session.Patch(ctx) != http.StatusOK {
		log.Println("Unpair: gagal memperbarui status BotSession menjadi unpaired ke core-api")
	}

	if b.Client == nil {
		return nil
	}

	if b.Client.Store == nil || b.Client.Store.ID == nil {
		b.Client.Disconnect()
		return nil
	}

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
