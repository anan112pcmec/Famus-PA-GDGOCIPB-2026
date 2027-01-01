package bot

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"

	"Murot-pa/bot-whatsapp/internal/cache"
	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	"Murot-pa/bot-whatsapp/internal/helper"
	websocket_event "Murot-pa/bot-whatsapp/internal/server/websocket/event"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (b *Bot) Pair(ctx context.Context, cancel context.CancelFunc, ws *websocket.Conn) (retErr error) {
	start := time.Now()
	IsFailed := true
	userID := "<nil>"
	if b != nil {
		userID = b.UserId.String()
	}

	log.Printf("[Bot.Pair] START user_id=%s", userID)

	notifyWS := func(eventName string, event any) {
		if ws == nil {
			log.Printf("[Bot.Pair] WS SKIP event=%s: websocket conn nil user_id=%s", eventName, userID)
			return
		}
		if err := ws.WriteJSON(event); err != nil {
			log.Printf("[Bot.Pair] WS FAIL event=%s user_id=%s err=%v", eventName, userID, err)
			return
		}
		log.Printf("[Bot.Pair] WS OK event=%s terkirim user_id=%s", eventName, userID)
	}

	defer func() {
		status := websocket_event.Success
		if IsFailed || retErr != nil {
			status = websocket_event.FailedPairing
			notifyWS(websocket_event.FailedPairing, websocket_event.NewPairingEvent(websocket_event.FailedPairing, nil))
			if cancel != nil {
				log.Printf("[Bot.Pair] memanggil cancel() user_id=%s", userID)
				cancel()
			}
		}
		if retErr != nil {
			log.Printf("[Bot.Pair] END status=%s user_id=%s dur=%s err=%v", status, userID, time.Since(start), retErr)
		} else {
			log.Printf("[Bot.Pair] END status=%s user_id=%s dur=%s", status, userID, time.Since(start))
		}
	}()

	if b == nil {
		log.Printf("[Bot.Pair] [1/9] FAIL: bot nil")
		return fmt.Errorf("bot tidak boleh nil")
	}

	log.Printf("[Bot.Pair] [1/9] Mengambil data pengguna dari cache user_id=%s", userID)
	u, stat := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if stat != http.StatusOK || u == nil {
		log.Printf("[Bot.Pair] [1/9] FAIL: gagal ambil cache user_id=%s status=%d u_nil=%v", userID, stat, u == nil)
		return fmt.Errorf("gagal mendapatkan data pengguna")
	}
	log.Printf("[Bot.Pair] [1/9] OK: data pengguna ditemukan user_id=%s status=%d", userID, stat)

	userData := u.GetUsers()
	if userData.PhoneNumber == nil || strings.TrimSpace(*userData.PhoneNumber) == "" {
		log.Printf("[Bot.Pair] [2/9] FAIL: nomor telepon kosong user_id=%s phone_nil=%v", userID, userData.PhoneNumber == nil)
		return fmt.Errorf("nomor telepon pengguna kosong")
	}
	phone := strings.TrimSpace(*userData.PhoneNumber)
	log.Printf("[Bot.Pair] [2/9] OK: nomor telepon valid user_id=%s phone=%s", userID, phone)

	if b.Client == nil {
		log.Printf("[Bot.Pair] [3/9] Client nil, mengambil container & membuat client baru user_id=%s", userID)
		c, err := getContainer(ctx)
		if err != nil {
			log.Printf("[Bot.Pair] [3/9] FAIL: getContainer error user_id=%s err=%v", userID, err)
			return err
		}

		b.Client = whatsmeow.NewClient(c.NewDevice(), nil)

		b.Client.AddEventHandler(func(evt any) {
			if _, ok := evt.(*events.LoggedOut); ok {
				log.Printf("[Bot.Pair] EVENT LoggedOut (permanent handler), clearQueues dipanggil user_id=%s", userID)
				b.clearQueues()
			}
		})
		log.Printf("[Bot.Pair] [3/9] OK: client whatsmeow baru dibuat user_id=%s", userID)
	} else {
		log.Printf("[Bot.Pair] [3/9] OK: memakai client whatsmeow yang sudah ada user_id=%s", userID)
	}

	// Sinyal penanda pairing selesai (aman dipicu lebih dari sekali).
	pairedDone := make(chan struct{}, 1)
	pairErrCh := make(chan error, 1)
	var once sync.Once
	markPaired := func(reason string) {
		once.Do(func() {
			log.Printf("[Bot.Pair] pairedDone ditutup (reason=%s) user_id=%s", reason, userID)
			close(pairedDone)
		})
	}

	// Handler sementara selama Pair berjalan supaya <-pairedDone tidak hang dan error WhatsApp tertangkap.
	pairHandlerID := b.Client.AddEventHandler(func(evt any) {
		switch e := evt.(type) {
		case *events.PairSuccess:
			log.Printf("[Bot.Pair] EVENT PairSuccess diterima user_id=%s", userID)

		case *events.Connected:
			log.Printf("[Bot.Pair] EVENT Connected diterima user_id=%s", userID)
			markPaired("Connected")
		case *events.PairError:
			log.Printf("[Bot.Pair] EVENT PairError diterima user_id=%s err=%v", userID, e.Error)
			select {
			case pairErrCh <- fmt.Errorf("pairing error dari whatsapp: %v", e.Error):
			default:
				log.Printf("[Bot.Pair] EVENT PairError diabaikan (pairErrCh sudah terisi) user_id=%s", userID)
			}
		case *events.LoggedOut:
			log.Printf("[Bot.Pair] EVENT LoggedOut diterima saat pairing user_id=%s", userID)
			select {
			case pairErrCh <- fmt.Errorf("sesi whatsapp logged out saat pairing"):
			default:
				log.Printf("[Bot.Pair] EVENT LoggedOut diabaikan (pairErrCh sudah terisi) user_id=%s", userID)
			}
		}
	})
	log.Printf("[Bot.Pair] [4/9] Temporary pairing event handler dipasang user_id=%s handler_id=%v", userID, pairHandlerID)
	defer func() {
		b.Client.RemoveEventHandler(pairHandlerID)
		log.Printf("[Bot.Pair] [4/9] Temporary pairing event handler dilepas user_id=%s handler_id=%v", userID, pairHandlerID)
	}()

	pairingStatus := models_enums.BotPairing
	requestedAt := time.Now()
	reqPair := pg_models.BotSession{
		UserID:             b.UserId,
		PhoneNumber:        userData.PhoneNumber,
		Status:             &pairingStatus,
		PairingRequestedAt: &requestedAt,
	}

	log.Printf("[Bot.Pair] [5/9] Menyimpan BotSession status=PAIRING user_id=%s phone=%s", userID, phone)
	if postStatus := reqPair.Post(ctx); postStatus < http.StatusOK || postStatus >= http.StatusMultipleChoices {
		log.Printf("[Bot.Pair] [5/9] FAIL: reqPair.Post gagal user_id=%s status=%d", userID, postStatus)
		return fmt.Errorf("gagal memperbarui state data bot session ke database")
	}
	log.Printf("[Bot.Pair] [5/9] OK: BotSession PAIRING tersimpan user_id=%s", userID)

	// Baru ambil ID session setelah Post berhasil.
	pairedStats, s := reqPair.Get(ctx)
	if s != http.StatusOK || len(pairedStats) == 0 {
		log.Printf("[Bot.Pair] [5/9] FAIL: reqPair.Get gagal/kosong user_id=%s status=%d len=%d", userID, s, len(pairedStats))
		return fmt.Errorf("gagal mengambil data bot session dari database (status=%d, len=%d)", s, len(pairedStats))
	}
	b.AddIdBotSession(pairedStats[0].ID)
	log.Printf("[Bot.Pair] [5/9] OK: IdBotSession disimpan user_id=%s session_id=%s", userID, pairedStats[0].ID)

	notifyWS(websocket_event.NewBotSessions, websocket_event.NewNotificationingRealtimeEvents(websocket_event.NewBotSessions, &pairedStats[0]))
	notifyWS("PAIRING", websocket_event.NewPairingEvent(websocket_event.Pairing, nil))

	// Buka koneksi socket ke WhatsApp; wajib dipanggil sebelum minta pairing code.
	log.Printf("[Bot.Pair] [6/9] Menghubungkan client whatsapp user_id=%s", userID)
	if err := b.Client.Connect(); err != nil {
		log.Printf("[Bot.Pair] [6/9] FAIL: Connect error user_id=%s err=%v", userID, err)
		return fmt.Errorf("gagal menghubungkan client whatsapp: %w", err)
	}
	log.Printf("[Bot.Pair] [6/9] OK: Connect berhasil user_id=%s", userID)

	// Kalau sesi sudah ada di store, langsung tandai paired tanpa minta kode baru.
	if b.Client.Store != nil && b.Client.Store.ID != nil {
		log.Printf("[Bot.Pair] [6/9] Sesi sudah ada di store (jid=%s), skip PairPhone user_id=%s", b.Client.Store.ID.String(), userID)
		markPaired("existing_store_session")
	} else {
		pnS, errn := helper.SanitizePhoneNumber(strings.TrimSpace(*userData.PhoneNumber))
		if errn != nil {
			log.Printf("[Bot.Pair] [6/9] FAIL: sanitasi nomor telepon gagal user_id=%s err=%v", userID, errn)
			return fmt.Errorf("gagal sanitasi nomor telepon: %w", errn)
		}

		fmt.Println("Ini nomor yang digunakan Pairing: ", pnS)

		log.Printf("[Bot.Pair] [6/9] Meminta pairing code ke WhatsApp user_id=%s phone=%s", userID, pnS)
		// Minta pairing code 8 digit ke whatsmeow pakai nomor HP kalau belum login.
		pairingCode, err := b.Client.PairPhone(
			ctx,
			pnS,
			true,
			whatsmeow.PairClientChrome,
			"Chrome (Linux)",
		)
		if err != nil {
			log.Printf("[Bot.Pair] [6/9] FAIL: PairPhone error user_id=%s err=%v", userID, err)
			return fmt.Errorf("gagal meminta pairing code: %w", err)
		}
		log.Printf("[Bot.Pair] [6/9] OK: pairing code didapat user_id=%s code=%s", userID, pairingCode) // hapus/masking di prod kalau sensitif

		notifyWS("CODE", websocket_event.NewPairingEvent(websocket_event.Code, &pairingCode))
	}

	// 1. Tunggu pairing selesai, error dari WhatsApp, atau pembatalan ctx.
	log.Printf("[Bot.Pair] [7/9] Menunggu konfirmasi pairing... user_id=%s", userID)
	select {
	case <-ctx.Done():
		log.Printf("[Bot.Pair] [7/9] FAIL: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
		return fmt.Errorf("pairing dibatalkan: %w", ctx.Err())
	case pairErr := <-pairErrCh:
		log.Printf("[Bot.Pair] [7/9] FAIL: menerima error dari pairErrCh user_id=%s err=%v", userID, pairErr)
		return pairErr
	case <-pairedDone:
		log.Printf("[Bot.Pair] [7/9] OK: sinyal pairedDone diterima user_id=%s", userID)
	}

	// 2. Update status ke paired di core-api.
	log.Printf("[Bot.Pair] [8/9] Mengambil IdBotSession dari struct Bot user_id=%s", userID)
	sessionID := b.GetIdBotSession()
	if sessionID == uuid.Nil {
		log.Printf("[Bot.Pair] [8/9] FAIL: IdBotSession kosong/nil user_id=%s", userID)
		return fmt.Errorf("gagal mendapatkan IdBotSession")
	}
	log.Printf("[Bot.Pair] [8/9] OK: IdBotSession ditemukan user_id=%s session_id=%s", userID, sessionID)

	pairedStatus := models_enums.BotPaired
	pairedAt := time.Now()
	reqPair.ID = sessionID
	reqPair.Status = &pairedStatus
	reqPair.PairedAt = &pairedAt

	log.Printf("[Bot.Pair] [9/9] Mengupdate BotSession ke PAIRED user_id=%s session_id=%s", userID, reqPair.ID)
	if patchStatus := reqPair.Patch(ctx); patchStatus != http.StatusOK {
		log.Printf("[Bot.Pair] [9/9] FAIL: reqPair.Patch gagal user_id=%s session_id=%s status=%d", userID, reqPair.ID, patchStatus)
		return fmt.Errorf("gagal memperbarui state data bot session paired ke database")
	}
	log.Printf("[Bot.Pair] [9/9] OK: BotSession PAIRED tersimpan user_id=%s session_id=%s", userID, reqPair.ID)

	notifyWS(websocket_event.EditBotSessions, websocket_event.NewNotificationingRealtimeEvents(websocket_event.EditBotSessions, &reqPair))
	notifyWS("PAIRED", websocket_event.NewPairingEvent(websocket_event.Paired, nil))

	IsFailed = false
	return nil
}

// Repair membekukan worker bot lewat b.Mutex.Lock(), menghapus sesi WhatsApp lama
// (tanpa menyentuh queue atau menghentikan background worker), melakukan pairing
// ulang ke nomor baru, lalu melepas lock agar seluruh worker lanjut berjalan.

func (b *Bot) Repair(ctx context.Context, phoneNumber string, c *websocket.Conn) (retErr error) {
	start := time.Now()
	isFailed := true
	userID := "<nil>"
	if b != nil {
		userID = b.UserId.String()
	}

	log.Printf("[Bot.Repair] START user_id=%s", userID)

	var getCacheWS func() *websocket.Conn

	sendWSEvent := func(eventName string, evt any) {
		if evt == nil {
			log.Printf("[Bot.Repair] WS SKIP event=%s: event nil user_id=%s", eventName, userID)
			return
		}

		var cacheWS *websocket.Conn
		if getCacheWS != nil {
			cacheWS = getCacheWS()
		}

		sent := false
		if cacheWS != nil {
			if err := cacheWS.WriteJSON(evt); err != nil {
				log.Printf("[Bot.Repair] WS FAIL (cache) event=%s user_id=%s err=%v", eventName, userID, err)
			} else {
				log.Printf("[Bot.Repair] WS OK (cache) event=%s terkirim user_id=%s", eventName, userID)
			}
			sent = true
		}

		if c != nil && c != cacheWS {
			if err := c.WriteJSON(evt); err != nil {
				log.Printf("[Bot.Repair] WS FAIL (conn) event=%s user_id=%s err=%v", eventName, userID, err)
			} else {
				log.Printf("[Bot.Repair] WS OK (conn) event=%s terkirim user_id=%s", eventName, userID)
			}
			sent = true
		}

		if !sent {
			log.Printf("[Bot.Repair] WS SKIP event=%s: koneksi websocket (cache & param c) nil user_id=%s", eventName, userID)
		}
	}

	sendPairingEvent := func(status string, code *string) {
		sendWSEvent(status, websocket_event.NewPairingEvent(status, code))
	}

	// Didaftarkan paling awal supaya jalan PALING AKHIR (setelah rollback & b.Mutex.Unlock()):
	// aman dari deadlock lock order b.Mutex -> u.Mutex dan memastikan setiap gagal memberi kabar WS.
	defer func() {
		status := "SUCCESS"
		if isFailed || retErr != nil {
			status = "FAILED"
			sendPairingEvent(websocket_event.FailedPairing, nil)
		}
		if retErr != nil {
			log.Printf("[Bot.Repair] END status=%s user_id=%s dur=%s err=%v", status, userID, time.Since(start), retErr)
		} else {
			log.Printf("[Bot.Repair] END status=%s user_id=%s dur=%s", status, userID, time.Since(start))
		}
	}()

	if b == nil {
		log.Printf("[Bot.Repair] [1/7] FAIL: bot belum diinisialisasi")
		return fmt.Errorf("bot belum diinisialisasi")
	}
	if ctx == nil {
		log.Printf("[Bot.Repair] [1/7] FAIL: context nil user_id=%s", userID)
		return fmt.Errorf("context tidak boleh nil")
	}

	log.Printf("[Bot.Repair] [1/7] Mengambil data pengguna dari cache user_id=%s", userID)
	u, stat := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	if stat != http.StatusOK || u == nil {
		log.Printf("[Bot.Repair] [1/7] FAIL: gagal ambil cache user_id=%s status=%d u_nil=%v", userID, stat, u == nil)
		return fmt.Errorf("gagal mendapatkan data pengguna")
	}
	log.Printf("[Bot.Repair] [1/7] OK: data pengguna ditemukan user_id=%s status=%d", userID, stat)

	getCacheWS = func() *websocket.Conn {
		u.Mutex.RLock()
		ws := u.Websocket
		u.Mutex.RUnlock()
		return ws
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
		log.Printf("[Bot.Repair] [2/7] FAIL: nomor telepon kosong user_id=%s", userID)
		return fmt.Errorf("nomor telepon wajib diisi untuk pairing code")
	}
	log.Printf("[Bot.Repair] [2/7] OK: nomor telepon valid user_id=%s phone=%s", userID, targetPhone)

	// Freeze seluruh worker yang mengambil b.Mutex.RLock() sampai Repair selesai.
	// Lock order selalu b.Mutex -> u.Mutex agar tidak deadlock dengan UserData.
	b.Mutex.Lock()
	defer b.Mutex.Unlock()

	sendPairingEvent(websocket_event.Unpairing, nil)

	// 1. Hapus sesi pairing sebelumnya (tanpa clearQueues & tanpa reset *ReferenceRN).
	log.Printf("[Bot.Repair] [3/7] Membersihkan sesi pairing lama user_id=%s", userID)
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
	if patchOldStatus := oldSession.Patch(cleanupCtx); patchOldStatus != http.StatusOK {
		log.Printf("[Bot.Repair] [3/7] WARN: gagal patch BotSession lama ke unpaired user_id=%s status=%d", userID, patchOldStatus)
	} else {
		log.Printf("[Bot.Repair] [3/7] OK: BotSession lama diupdate ke unpaired user_id=%s", userID)
		sendWSEvent(websocket_event.EditBotSessions, websocket_event.NewNotificationingRealtimeEvents(websocket_event.EditBotSessions, &oldSession))
	}

	if b.Client != nil {
		b.Client.RemoveEventHandlers()
		if b.Client.Store != nil && b.Client.Store.ID != nil {
			log.Printf("[Bot.Repair] [3/7] Logout client lama user_id=%s jid=%s", userID, b.Client.Store.ID.String())
			if err := b.Client.Logout(cleanupCtx); err != nil {
				log.Printf("[Bot.Repair] [3/7] WARN: gagal logout ke server WhatsApp user_id=%s err=%v, lanjut hapus sesi lokal", userID, err)
				b.Client.Disconnect()
				if delErr := b.Client.Store.Delete(cleanupCtx); delErr != nil {
					log.Printf("[Bot.Repair] [3/7] FAIL: gagal hapus sesi lama di db whatsmeow user_id=%s err=%v", userID, delErr)
					b.Client = nil
					cancel()
					sendPairingEvent(websocket_event.Unpaired, nil)
					return fmt.Errorf("gagal menghapus sesi lama di db whatsmeow: %w", delErr)
				}
				log.Printf("[Bot.Repair] [3/7] OK: sesi lama di db whatsmeow terhapus user_id=%s", userID)
			} else {
				log.Printf("[Bot.Repair] [3/7] OK: logout client lama berhasil user_id=%s", userID)
			}
		} else {
			log.Printf("[Bot.Repair] [3/7] Client lama tidak punya Store.ID, langsung Disconnect user_id=%s", userID)
		}
		b.Client.Disconnect()
		b.Client = nil
	} else {
		log.Printf("[Bot.Repair] [3/7] Client lama nil, lewati logout/disconnect user_id=%s", userID)
	}
	cancel()
	log.Printf("[Bot.Repair] [3/7] OK: pembersihan sesi lama selesai user_id=%s", userID)

	// 2. Buat client & device store baru untuk pairing ulang.
	log.Printf("[Bot.Repair] [4/7] Mengambil container & membuat client whatsmeow baru user_id=%s", userID)
	storeContainer, err := getContainer(ctx)
	if err != nil {
		log.Printf("[Bot.Repair] [4/7] FAIL: getContainer error user_id=%s err=%v", userID, err)
		sendPairingEvent(websocket_event.Unpaired, nil)
		return err
	}

	newClient := whatsmeow.NewClient(storeContainer.NewDevice(), nil)
	b.Client = newClient

	// Rollback otomatis (LIFO): jalan SEBELUM defer b.Mutex.Unlock() jika step 3-5 gagal.
	pairedCommitted := false
	defer func() {
		if pairedCommitted {
			return
		}
		log.Printf("[Bot.Repair] ROLLBACK START: membersihkan newClient karena Repair gagal user_id=%s", userID)
		cleanCtx, cleanCancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cleanCancel()

		newClient.RemoveEventHandlers()
		if newClient.Store != nil && newClient.Store.ID != nil {
			if err := newClient.Logout(cleanCtx); err != nil {
				log.Printf("[Bot.Repair] ROLLBACK WARN: logout newClient gagal user_id=%s err=%v, lanjut hapus store lokal", userID, err)
				newClient.Disconnect()
				if delErr := newClient.Store.Delete(cleanCtx); delErr != nil {
					log.Printf("[Bot.Repair] ROLLBACK WARN: delete store newClient gagal user_id=%s err=%v", userID, delErr)
				}
			}
		}
		newClient.Disconnect()
		if b.Client == newClient {
			b.Client = nil
		}
		log.Printf("[Bot.Repair] ROLLBACK END user_id=%s", userID)
	}()

	pairedDone := make(chan struct{}, 1)
	pairSuccess := make(chan struct{})
	pairErrCh := make(chan error, 1)
	var once sync.Once
	var successOnce sync.Once

	markPaired := func() {
		once.Do(func() {
			log.Printf("[Bot.Repair] pairedDone ditutup user_id=%s", userID)
			close(pairedDone)
		})
	}

	// Pasang ulang handler persistent milik bot pada client baru.
	// Kalau ada handler pesan/contact lain yang biasanya dipasang di Pair/Run,
	// daftarkan ulang juga di sini.
	newClient.AddEventHandler(func(evt any) {
		if _, ok := evt.(*events.LoggedOut); ok {
			log.Printf("[Bot.Repair] EVENT LoggedOut (permanent handler), clearQueues dipanggil user_id=%s", userID)
			b.clearQueues()
		}
	})

	pairHandlerID := newClient.AddEventHandler(func(evt any) {
		switch e := evt.(type) {
		case *events.PairSuccess:
			log.Printf("[Bot.Repair] EVENT PairSuccess diterima user_id=%s", userID)
			successOnce.Do(func() {
				close(pairSuccess)
			})
		case *events.Connected:
			select {
			case <-pairSuccess:
				log.Printf("[Bot.Repair] EVENT Connected diterima setelah PairSuccess user_id=%s", userID)
				markPaired()
			default:
				log.Printf("[Bot.Repair] EVENT Connected diterima sebelum PairSuccess (diabaikan) user_id=%s", userID)
			}
		case *events.PairError:
			log.Printf("[Bot.Repair] EVENT PairError diterima user_id=%s err=%v", userID, e.Error)
			select {
			case pairErrCh <- fmt.Errorf("pairing gagal di sisi client: %w", e.Error):
			default:
				log.Printf("[Bot.Repair] EVENT PairError diabaikan (pairErrCh sudah terisi) user_id=%s", userID)
			}
		}
	})
	log.Printf("[Bot.Repair] [4/7] OK: client baru & handler pairing terpasang user_id=%s handler_id=%v", userID, pairHandlerID)

	// 3. Simpan sesi pairing baru ke core-api.
	pairingStatus := models_enums.BotPairing
	requestedAt := time.Now()
	reqPair := pg_models.BotSession{
		UserID:             b.UserId,
		PhoneNumber:        &targetPhone,
		Status:             &pairingStatus,
		PairingRequestedAt: &requestedAt,
	}

	log.Printf("[Bot.Repair] [5/7] Menyimpan BotSession baru status=PAIRING user_id=%s phone=%s", userID, targetPhone)
	if postStatus := reqPair.Post(ctx); postStatus < http.StatusOK || postStatus >= http.StatusMultipleChoices {
		log.Printf("[Bot.Repair] [5/7] FAIL: reqPair.Post gagal user_id=%s status=%d", userID, postStatus)
		sendPairingEvent(websocket_event.Unpaired, nil)
		return fmt.Errorf("gagal memperbarui state data bot session ke database")
	}
	log.Printf("[Bot.Repair] [5/7] OK: BotSession PAIRING tersimpan user_id=%s session_id=%s", userID, reqPair.ID)
	sendWSEvent(websocket_event.NewBotSessions, websocket_event.NewNotificationingRealtimeEvents(websocket_event.NewBotSessions, &reqPair))

	markUnpaired := func(reason string, session pg_models.BotSession) {
		log.Printf("[Bot.Repair] markUnpaired dipanggil (reason=%s) user_id=%s session_id=%s", reason, userID, session.ID)
		patchCtx, patchCancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer patchCancel()

		failEndedAt := time.Now()
		unpaired := models_enums.BotUnpaired
		session.Status = &unpaired
		session.EndedAt = &failEndedAt

		if patchStatus := session.Patch(patchCtx); patchStatus != http.StatusOK {
			log.Printf("[Bot.Repair] FAIL: patch status BotUnpaired ke core-api gagal user_id=%s session_id=%s status=%d", userID, session.ID, patchStatus)
		} else {
			log.Printf("[Bot.Repair] OK: status BotUnpaired dipatch ke core-api user_id=%s session_id=%s", userID, session.ID)
			sendWSEvent(websocket_event.EditBotSessions, websocket_event.NewNotificationingRealtimeEvents(websocket_event.EditBotSessions, &session))
		}
		sendPairingEvent(websocket_event.Unpaired, nil)
	}

	sendPairingEvent(websocket_event.Pairing, nil)

	log.Printf("[Bot.Repair] [5/7] Menghubungkan newClient ke WhatsApp user_id=%s", userID)
	if err := newClient.Connect(); err != nil {
		log.Printf("[Bot.Repair] [5/7] FAIL: newClient.Connect error user_id=%s err=%v", userID, err)
		markUnpaired("connect_error", reqPair)
		return fmt.Errorf("gagal menghubungkan client whatsapp: %w", err)
	}
	log.Printf("[Bot.Repair] [5/7] OK: newClient.Connect berhasil user_id=%s", userID)

	log.Printf("[Bot.Repair] [5/7] Meminta pairing code ke WhatsApp user_id=%s phone=%s", userID, targetPhone)
	pairingCode, err := newClient.PairPhone(
		ctx,
		targetPhone,
		true,
		whatsmeow.PairClientChrome,
		"Chrome (Linux)",
	)
	if err != nil {
		log.Printf("[Bot.Repair] [5/7] FAIL: PairPhone error user_id=%s err=%v", userID, err)
		markUnpaired("pair_phone_error", reqPair)
		return fmt.Errorf("gagal meminta pairing code: %w", err)
	}
	log.Printf("[Bot.Repair] [5/7] OK: pairing code didapat user_id=%s code=%s", userID, pairingCode) // hapus/masking di prod kalau sensitif

	sendPairingEvent(websocket_event.Code, &pairingCode)

	// 4. Tunggu pairing selesai (PairSuccess -> Connected).
	log.Printf("[Bot.Repair] [6/7] Menunggu konfirmasi pairing (PairSuccess -> Connected)... user_id=%s", userID)
	select {
	case <-ctx.Done():
		log.Printf("[Bot.Repair] [6/7] FAIL: ctx dibatalkan user_id=%s err=%v", userID, ctx.Err())
		markUnpaired("ctx_done", reqPair)
		return fmt.Errorf("pairing dibatalkan: %w", ctx.Err())
	case pairErr := <-pairErrCh:
		log.Printf("[Bot.Repair] [6/7] FAIL: menerima error dari pairErrCh user_id=%s err=%v", userID, pairErr)
		markUnpaired("pair_error_event", reqPair)
		return pairErr
	case <-pairedDone:
		log.Printf("[Bot.Repair] [6/7] OK: sinyal pairedDone diterima user_id=%s", userID)
	}

	newClient.RemoveEventHandler(pairHandlerID)
	log.Printf("[Bot.Repair] [6/7] Temporary pairing event handler dilepas user_id=%s handler_id=%v", userID, pairHandlerID)

	// 5. Update status paired di core-api & sinkronkan nomor baru ke cache.
	pairedStatus := models_enums.BotPaired
	pairedAt := time.Now()
	reqPair.Status = &pairedStatus
	reqPair.PairedAt = &pairedAt

	log.Printf("[Bot.Repair] [7/7] Mengupdate BotSession ke PAIRED user_id=%s session_id=%s", userID, reqPair.ID)
	if pairedPatchStatus := reqPair.Patch(ctx); pairedPatchStatus != http.StatusOK {
		log.Printf("[Bot.Repair] [7/7] FAIL: reqPair.Patch PAIRED gagal user_id=%s session_id=%s status=%d", userID, reqPair.ID, pairedPatchStatus)
		markUnpaired("patch_paired_error", reqPair)
		return fmt.Errorf("gagal memperbarui state data bot session paired ke database")
	}
	log.Printf("[Bot.Repair] [7/7] OK: BotSession PAIRED tersimpan user_id=%s session_id=%s", userID, reqPair.ID)
	sendWSEvent(websocket_event.EditBotSessions, websocket_event.NewNotificationingRealtimeEvents(websocket_event.EditBotSessions, &reqPair))

	// Update langsung di bawah u.Mutex (jangan panggil u.UpdateUsers agar tidak
	// memicu ulang channel PhoneNumberChanged).
	u.Mutex.Lock()
	if u.Users != nil {
		phoneCopy := targetPhone
		u.Users.PhoneNumber = &phoneCopy
	}
	u.Mutex.Unlock()

	pairedCommitted = true
	isFailed = false
	sendPairingEvent(websocket_event.Paired, nil)

	// Tidak memanggil b.Run(ctx): semua goroutine background & isi queue tetap hidup
	// dan otomatis lanjut begitu defer b.Mutex.Unlock() lepas.
	return nil
}

// Unpair melepas perangkat dan menghapus seluruh data sesinya secara aman
// menggunakan context sendiri agar tetap berjalan meski context induk sudah di-cancel.

func (b *Bot) Unpair(c *websocket.Conn) (retErr error) {
	start := time.Now()
	isFailed := true
	localCleared := false
	userID := "<nil>"
	if b != nil {
		userID = b.UserId.String()
	}

	log.Printf("[Bot.Unpair] START user_id=%s", userID)

	notifyWSEvent := func(cacheWS *websocket.Conn, eventName string, evt any) {
		if evt == nil {
			log.Printf("[Bot.Unpair] WS SKIP event=%s: event nil user_id=%s", eventName, userID)
			return
		}

		sent := false
		if cacheWS != nil {
			if err := cacheWS.WriteJSON(evt); err != nil {
				log.Printf("[Bot.Unpair] WS FAIL (cache) event=%s user_id=%s err=%v", eventName, userID, err)
			} else {
				log.Printf("[Bot.Unpair] WS OK (cache) event=%s terkirim user_id=%s", eventName, userID)
			}
			sent = true
		}

		if c != nil && c != cacheWS {
			if err := c.WriteJSON(evt); err != nil {
				log.Printf("[Bot.Unpair] WS FAIL (conn) event=%s user_id=%s err=%v", eventName, userID, err)
			} else {
				log.Printf("[Bot.Unpair] WS OK (conn) event=%s terkirim user_id=%s", eventName, userID)
			}
			sent = true
		}

		if !sent {
			log.Printf("[Bot.Unpair] WS SKIP event=%s: koneksi websocket (cache & param c) nil user_id=%s", eventName, userID)
		}
	}

	notifyWS := func(cacheWS *websocket.Conn, eventName string, eventStatus string) {
		notifyWSEvent(cacheWS, eventName, websocket_event.NewPairingEvent(eventStatus, nil))
	}

	if b == nil {
		log.Printf("[Bot.Unpair] [1/4] FAIL: bot nil")
		notifyWS(nil, "FAILED_PAIRING", websocket_event.FailedPairing)
		log.Printf("[Bot.Unpair] END status=FAILED user_id=%s dur=%s", userID, time.Since(start))
		return nil
	}

	defer func() {
		status := "SUCCESS"
		if isFailed || retErr != nil {
			status = "FAILED"
		}
		if retErr != nil {
			log.Printf("[Bot.Unpair] END status=%s user_id=%s dur=%s err=%v", status, userID, time.Since(start), retErr)
		} else {
			log.Printf("[Bot.Unpair] END status=%s user_id=%s dur=%s", status, userID, time.Since(start))
		}
	}()

	defer func() {
		log.Printf("[Bot.Unpair] clearQueues dipanggil user_id=%s", userID)
		b.clearQueues()
	}()

	// Pakai context sendiri agar update DB & logout tetap jalan
	// walau ctx bot induk sudah dibatalkan.

	ctx := context.Background()

	// Pastikan notifikasi WebSocket & pembersihan cache jalan di semua jalur keluar
	// (termasuk saat b.Client == nil, Store.ID == nil, atau Logout gagal).
	defer func() {
		var cacheWS *websocket.Conn
		u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String())
		if status != http.StatusOK || u == nil {
			log.Printf("[Bot.Unpair] WARN: gagal ambil data pengguna dari cache user_id=%s status=%d u_nil=%v", userID, status, u == nil)
		} else {
			// Ambil pointer websocket di bawah RLock dan kirim event SEBELUM DeleteUsers,
			// karena DeleteUsers mengosongkan u.Websocket = nil dan menutup koneksinya.
			u.Mutex.RLock()
			cacheWS = u.Websocket
			u.Mutex.RUnlock()
		}

		if localCleared {
			notifyWS(cacheWS, "UNPAIRED", websocket_event.Unpaired)
		}
		if isFailed || retErr != nil {
			notifyWS(cacheWS, "FAILED_PAIRING", websocket_event.FailedPairing)
		}

		if status != http.StatusOK || u == nil {
			return
		}

		// Jika u sudah lebih dulu dibersihkan oleh actionUnpairing, DeleteUsers mengembalikan 404.
		if delStatus := u.DeleteUsers(b.UserId); delStatus != http.StatusOK && delStatus != http.StatusNotFound {
			log.Printf("[Bot.Unpair] WARN: gagal menghapus user data dari cache user_id=%s status=%d", userID, delStatus)
		} else {
			log.Printf("[Bot.Unpair] OK: user data dibersihkan dari cache user_id=%s status=%d", userID, delStatus)
		}
	}()

	// Update status BotSession ke core-api langsung pakai IdBotSession dari struct Bot
	log.Printf("[Bot.Unpair] [1/4] Mengambil IdBotSession dari struct Bot user_id=%s", userID)
	sessionID := b.GetIdBotSession()
	if sessionID == uuid.Nil {
		log.Printf("[Bot.Unpair] [1/4] WARN: IdBotSession kosong/nil user_id=%s", userID)
		log.Printf("[Bot.Unpair] [2/4] SKIP: update BotSession dilewati karena IdBotSession tidak tersedia user_id=%s", userID)
	} else {
		log.Printf("[Bot.Unpair] [1/4] OK: IdBotSession ditemukan user_id=%s session_id=%s", userID, sessionID)

		endedAt := time.Now()
		unpairedStatus := models_enums.BotUnpaired
		botSession := pg_models.BotSession{
			ID:      sessionID,
			UserID:  b.UserId,
			Status:  &unpairedStatus,
			EndedAt: &endedAt,
		}

		log.Printf("[Bot.Unpair] [2/4] Mengupdate BotSession ke UNPAIRED user_id=%s session_id=%s", userID, sessionID)
		if s := botSession.Patch(ctx); s != http.StatusOK {
			log.Printf("[Bot.Unpair] [2/4] FAIL: gagal memperbarui status BotSession menjadi unpaired user_id=%s session_id=%s status=%d", userID, sessionID, s)
		} else {
			log.Printf("[Bot.Unpair] [2/4] OK: BotSession diupdate ke UNPAIRED user_id=%s session_id=%s", userID, sessionID)
			var cacheWS *websocket.Conn
			if u, status := cache.GlobalUsersDataCache.GetData(b.UserId.String()); status == http.StatusOK && u != nil {
				u.Mutex.RLock()
				cacheWS = u.Websocket
				u.Mutex.RUnlock()
			}
			notifyWSEvent(cacheWS, websocket_event.EditBotSessions, websocket_event.NewNotificationingRealtimeEvents(websocket_event.EditBotSessions, &botSession))
		}
		b.DeleteIdBotSession()
	}

	if b.Client == nil {
		log.Printf("[Bot.Unpair] [3/4] Client nil, tidak ada sesi whatsmeow yang perlu diputus user_id=%s", userID)
		log.Printf("[Bot.Unpair] [4/4] SKIP: Logout tidak diperlukan user_id=%s", userID)
		localCleared = true
		isFailed = false
		return nil
	}

	if b.Client.Store == nil || b.Client.Store.ID == nil {
		log.Printf("[Bot.Unpair] [3/4] Store atau Store.ID nil, langsung Disconnect user_id=%s", userID)
		b.Client.Disconnect()
		log.Printf("[Bot.Unpair] [4/4] SKIP: Logout tidak diperlukan user_id=%s", userID)
		localCleared = true
		isFailed = false
		return nil
	}

	log.Printf("[Bot.Unpair] [3/4] OK: client aktif ditemukan user_id=%s jid=%s", userID, b.Client.Store.ID.String())
	log.Printf("[Bot.Unpair] [4/4] Melakukan Logout ke server WhatsApp user_id=%s", userID)
	if err := b.Client.Logout(ctx); err != nil {
		log.Printf("[Bot.Unpair] [4/4] WARN: Logout ke server gagal user_id=%s err=%v, lanjut Disconnect & hapus store lokal", userID, err)
		// Jika Logout gagal di whatsmeow, disconnect dan hapus store lokal tidak jalan otomatis.
		b.Client.Disconnect()
		if delErr := b.Client.Store.Delete(ctx); delErr != nil {
			log.Printf("[Bot.Unpair] [4/4] FAIL: Store.Delete gagal user_id=%s err=%v", userID, delErr)
			return fmt.Errorf("gagal hapus sesi: %w", delErr)
		}
		localCleared = true
		log.Printf("[Bot.Unpair] [4/4] WARN: sesi lokal terhapus, tetapi Logout ke server gagal user_id=%s", userID)
		return fmt.Errorf("sesi lokal terhapus, tapi gagal unpair di server: %w", err)
	}

	log.Printf("[Bot.Unpair] [4/4] OK: Logout berhasil user_id=%s", userID)
	localCleared = true
	isFailed = false
	return nil
}
