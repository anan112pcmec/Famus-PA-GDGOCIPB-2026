# Murot-pa bot-whatsapp (init project)

## Jalankan
Butuh Go 1.26+, PostgreSQL, dan core-api yang hidup.

    cp .env.example .env    # isi SERVER_KEY_AES256_GCM
    go mod tidy
    go run ./cmd/bot

## Wajib dicocokkan dengan core-api (masih asumsi)
1. Path dan bentuk response: `internal/core/paths.go`, `internal/core/client.go`.
2. Format enkripsi Gemini key: `internal/crypto/crypto.go`.
3. Body request core-api -> bot: `internal/httprouter/handlers.go`.

## Alur hidup goroutine
- main: load config -> buka store whatsmeow -> nyalakan http_router & websocket -> tunggu SIGINT/SIGTERM -> matikan server -> disconnect semua bot (tanpa logout).
- http_router (:8081, internal): validasi body -> kirim command ke goroutine bot -> tunggu balasan (504 kalau lewat batas).
- websocket (:8082, publik): HANDSHAKE -> PAIRING / CHECK_STATUS / UNPAIRING / SEND_MESSAGE.
- bot_whatsapp (1 per user): ambil data -> uji Gemini -> insert sesi PAIRING -> pairing code -> PairSuccess = PAIRED -> layani command & event -> cleanup.

## Protokol websocket
URL: `/api/v1/bot-application`. Request `{"action": n, "payload": {...}}`, response `{"event": n, "payload": {...}}`.

| action | payload |
|---|---|
| 1 HANDSHAKE | user_id |
| 2 PAIRING | - |
| 3 CHECK_STATUS | - |
| 4 UNPAIRING | - |
| 5 SEND_MESSAGE | decision (approve/reject), draft_id, target_jid, text |

Event: 1 CODE_PAIRING, 2 SESSION_STATUS, 3 UNPAIRED, 4 LLM_CREDENTIAL, 5 NRT (belum dipakai), 6 SEND_RESULT (tambahan).

## Belum dikerjakan
Token/auth (HTTP, websocket, core-api, cek origin).
Recovery sesi, terima/edit/hapus pesan, scan kontak/grup/komunitas, eksekusi scheduled chat
(datanya baru disimpan di cache), skill Gemini, retry Gemini saat runtime, email.
Setelah restart, user harus pairing ulang (status jadi `paired_tidak_aktif`).
