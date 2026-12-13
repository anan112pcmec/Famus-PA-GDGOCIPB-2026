# Famus-PA

Asisten pribadi WhatsApp berbasis AI + Web Dashboard (Human-AI Collaboration).
Rancangan lengkap ada di `Rancangan-Kotor/`.

## Struktur

```
Aplikasi/
├── bot_whatsapp/          Go · Fiber · whatsmeow            (:8081)
├── message-processor-api/ Go · Fiber · GORM · Meili · MinIO · Gemini (:8080)
└── web-dashboard/         SvelteKit 3 · TypeScript · Tailwind 4 (:5173)
docker-compose.yml         Postgres (:5432) + Meilisearch (:7700) + MinIO (:9000, console :9001) untuk dev
```

Alur data: `WhatsApp ⇄ bot_whatsapp ⇄ message-processor-api ⇄ web-dashboard`

## Menjalankan (dev)

```bash
# 1. Infra
docker compose up -d

# 2. Message-Processor-API
cd Aplikasi/message-processor-api
cp .env.example .env
go mod tidy          # pertama kali: resolve dependency
go run ./cmd/api

# 3. Bot WhatsApp
cd Aplikasi/bot_whatsapp
cp .env.example .env
go mod tidy
go run ./cmd/bot

# 4. Web Dashboard
cd Aplikasi/web-dashboard
npm install
npm run dev
```

Cek: `curl localhost:8080/health` (status Postgres, Meilisearch, MinIO, Gemini) dan buka http://localhost:5173.

`INTERNAL_TOKEN` harus sama di kedua `.env` Go (autentikasi bot <-> processor).

## Yang sudah ada (skeleton)

- **bot_whatsapp**: wrapper whatsmeow (connect, pairing code, event pesan), HTTP internal (`/internal/status`, `/internal/pairing`), client ke processor.
- **message-processor-api**: Fiber + semua route `/api/v1/*` sebagai stub `501`, endpoint internal `/internal/v1/ingest/messages`, koneksi GORM/Meilisearch/MinIO/Gemini tanpa model. MinIO: `storage.MediaStore` (Put/Get/PresignedURL/Remove) + bucket dibuat otomatis saat startup; route `/internal/v1/ingest/media` dan `/api/v1/media/:id` masih stub.
- **web-dashboard**: layout + sidebar, halaman placeholder tiap fitur, login/register, API client, proxy `/api` ke processor.

## Catatan

- **MinIO**: image resmi `minio/minio` sudah dihapus dari Docker Hub dan edisi community diarsipkan upstream, jadi compose memakai image Chainguard. Kode memakai `minio-go` (protokol S3), jadi storage bisa diganti S3-compatible lain tanpa ubah kode pemanggil.
- Belum ada skema DB, model, migrasi, auth, maupun logika klasifikasi/summarize.
- `require.txt` di tiap app boleh dihapus, sudah digantikan `go.mod` / `package.json`.
- SvelteKit 3: config ada di `vite.config.ts` (tidak ada `svelte.config.js`), import lib pakai `#lib/...` dengan ekstensi file (bukan `$lib`).
