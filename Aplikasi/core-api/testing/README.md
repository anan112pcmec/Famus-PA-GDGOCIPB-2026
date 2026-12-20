# k6 API tests (TypeScript)

60 file test = 15 target x 4 method (POST/GET/PATCH/DELETE). Tiap file punya 2 skema:
`data_lengkap` dan `data_kurang`. User induk dan record dibuat/dihapus otomatis (tag `[fixture]`).

## Kebutuhan
- k6 >= 1.0 (menjalankan `.ts` langsung, tanpa bundler)
- Node >= 18 (type-check dan script run-all)

## Struktur
    src/config.ts          BASE_URL, enum, opsi scenario
    src/lib/               helpers, specs (data uji per target), runners, types
    src/tests/<target>/    post|get|patch|delete .test.ts
    scripts/run-all.mjs    jalankan semua test + ringkasan

## Menjalankan satu file
    k6 run src/tests/users/post.test.ts
    k6 run -e BASE_URL=http://localhost:3000 -e VUS=5 -e ITERATIONS=20 src/tests/transactions/get.test.ts

## Menjalankan semua
    npm install                       # sekali, untuk type-check
    npm run test:all                  # 60 file, berurutan, ada ringkasan lulus/gagal
    npm run test:bail                 # berhenti di kegagalan pertama
    node scripts/run-all.mjs transactions            # filter berdasarkan path
    node scripts/run-all.mjs users/post              # satu file
    BASE_URL=http://host:3000 VUS=3 ITERATIONS=10 node scripts/run-all.mjs
    node scripts/run-all.mjs -- --http-debug         # argumen setelah "--" diteruskan ke k6

Exit code script = 0 jika semua lulus, 1 jika ada yang gagal. Ringkasan per file ada di `results/`.

## Env
BASE_URL, VUS, ITERATIONS, USER_ID (fallback), CHAT_TYPE, RELATION_LABEL, CHAT_KIND, ENTITY,
TRANSACTION_TYPE, THREAT_LEVEL, HARI.

## Type-check
    npm run typecheck
