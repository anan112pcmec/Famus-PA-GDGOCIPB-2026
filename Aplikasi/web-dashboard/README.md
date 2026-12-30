# Murot-PA Web (Desktop — SvelteKit 5 + Tailwind CSS v4)

Konversi lengkap 14 halaman **Desktop** dari `Murot-PA UI Web Desktop dan HP (1).html` ke proyek SvelteKit 5 siap jalan (`@sveltejs/adapter-static`, tanpa `+server.ts`) dengan **Tailwind CSS v4** (`@tailwindcss/vite`).

## Struktur Route

### `(landing-page)`
- `/` — Halaman Web (Desktop)
- `/kebijakan-batasan` — Kebijakan & Batasan (Desktop)
- `/daftar` — Daftar (Desktop)
- `/masuk` — Masuk (Desktop)

### `(application)`
- `/pairing` — Pairing WhatsApp (Desktop)
- `/ringkasan` — Ringkasan (Desktop)
- `/chat` — Chat (30 data ruang + panel Pesan Terjadwal) (Desktop)
- `/relasi` — Relasi & Label AI (Desktop)
- `/keuangan` — Keuangan & Donut Arus Uang (Desktop)
- `/asisten` — Asisten & Persona (Desktop)
- `/chat-ai` — Chat penuh dengan AI & Edit Asisten AI (Desktop)
- `/prompt` — Konfigurasi Prompt (`Level ancaman`, `Tipe chat`, `Transaksi`) (Desktop)
- `/pengaturan` — Pengaturan Profil, Privasi, Bobot Chat/Relasi & Sesi WhatsApp (Desktop)
- `/kredensial` — Ubah Password & API Key Gemini (Desktop)

## Arsitektur & Styling
- **Tailwind CSS v4 (`^4.3.5`) + `@tailwindcss/vite` (`^4.3.5`)**: plugin `tailwindcss()` terpasang sebelum `sveltekit()` di `vite.config.ts`.
- **Design Tokens & Component Primitives**: `@import "tailwindcss";`, `@theme`, `@layer base`, dan `@layer components` (`.murot-btn`, `.murot-input`, `.murot-toast`, `.murot-nav-link`) ada di `src/app.css`.
- **Inline `style=` minimal**: seluruh styling statis di file `.svelte` sudah dikonversi ke kelas utilitas Tailwind; atribut `style=` yang tersisa hanya untuk nilai dinamis dari data runtime (warna skor/kategori, persentase bar, dan `clip-path` donut chart).
- **Zero `+server.ts`** (pure frontend SPA/static via `adapter-static`).
- **Global State**: `src/lib/state/global.svelte.ts` (`pairingStatus`: `'Paired' | 'Unpaired'`, `credential`: `{ id, email, nomor_telephone }`, dan toast global).
- **Per-route pattern**: setiap route memiliki `+page.ts`, `blueprint.ts` (1 class stateless tanpa rune Svelte), `+state.svelte.ts` (rune Svelte 5 `$state`), dan `+page.svelte`.
- **Self-hosted font**: Inter (`400`, `600`, `700`) di `static/fonts/`.

## Menjalankan Proyek
```bash
npm install
npm run dev
# atau cek tipe & build statis:
npm run check
npm run build
```
