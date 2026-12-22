# Murot-pa bot-whatsapp

Belum pernah di-compile. Jalankan `go mod tidy && go build ./...` dulu, perbaiki error kalau ada.

    cp .env.example .env    # isi SERVER_KEY_AES256_GCM
    go run ./cmd/bot

## Goroutine
- main: config -> store whatsmeow -> http_router + websocket -> muat model_rate_limit -> Pemulihan Sesi -> tunggu SIGINT/SIGTERM -> matikan server -> disconnect semua bot (tanpa logout).
- http_router (HTTP_ADDR, internal): endpoint design `/api/v1/...`, tiap request dijalankan di dalam goroutine bot milik user.
- websocket (WS_ADDR, `/api/v1/bot-application`): HANDSHAKE(1) PAIRING(2) CHECK_STATUS(3) UNPAIRING(4) SEND_MESSAGE(5).
- bot_whatsapp (1 per user): ambil data -> pairing / recovery -> Setup Koneksi -> terima/edit/hapus pesan, buffer AI, scan kontak, scheduler, balasan otomatis.

## Event ke dashboard
1 CODE_PAIRING, 2 SESSION_STATUS, 3 UNPAIRED, 4 LLM_CREDENTIAL, 5 NRT, 6 SEND_FAILED (send_now gagal), 7 SEND_RESULT (ack, tambahan).
SEND_MESSAGE decision: `approve` / `reject` (HITL) / `send_now` (hanya mode unsafe_realtime_monitoring).

## Yang gw putuskan sendiri (cek)
- Tanpa auth: handshake cuma `{"user_id": "..."}`.
- Bentuk tabel `user_model_preference` (mode, text_model, media_model, summarize_model) dan `model_rate_limit` (model, rpd, tpm) = tebakan, samakan dengan core-api.
- Default kuota kalau model belum tercatat: RPD 200, TPM 10000 (`internal/bot/ai.go`).
- Prompt dikirim sebagai teks biasa, bukan systemInstruction/JSON mode (Gemma menolaknya). "Skill" = instruksi yang ditempel di tiap prompt.
- Balasan otomatis hanya ke chat pribadi (bukan grup). Idle = 5 menit tanpa pesan keluar pengguna.
- Hapus pesan selalu diteruskan ke core-api, tidak bergantung cache 15 menit. Edit tetap diabaikan kalau tidak ada di cache.
- Dekripsi key gagal: bot tetap hidup tanpa AI + alert DEGRADED. Binding gagal saat pairing: pembuatan dibatalkan. Saat recovery: bot tetap hidup tanpa AI.
- Scan kontak jalan 15 detik setelah Connected pertama, melewati entitas yang sudah ada di cache.
- chat_type dibiarkan bebas selama diawali `OBROLAN_` (daftar enum-nya belum ada di rancangan). `classified_by` diisi `AI`.
- Transaksi (tabel transactions) belum dibuat; hanya transaction_type di NRT.

## Asumsi core-api (samakan di `internal/core/paths.go`)
Semua path core-api, bentuk response, endpoint batch simpan chat_entities, endpoint pesan/media/email, dan format enkripsi Gemini key (`internal/crypto`).
