#!/usr/bin/env node
// Jalankan semua test k6 di src/tests satu per satu, lalu tampilkan ringkasan.
//   node scripts/run-all.mjs               -> semua
//   node scripts/run-all.mjs users         -> nama file mengandung "users"
//   node scripts/run-all.mjs --bail        -> berhenti di kegagalan pertama
// BASE_URL dll otomatis terbaca k6 lewat env.
import { spawnSync } from 'node:child_process';
import { readdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const args = process.argv.slice(2);
const bail = args.includes('--bail');
const filters = args.filter((a) => !a.startsWith('--'));

const files = readdirSync(join(root, 'src', 'tests'))
  .filter((f) => f.endsWith('.test.ts') && (filters.length === 0 || filters.some((x) => f.includes(x))))
  .sort();

if (files.length === 0) {
  console.error('Tidak ada file test yang cocok.');
  process.exit(2);
}

const rows = [];
for (const f of files) {
  console.log(`\n=== ${f}`);
  const r = spawnSync('k6', ['run', '--quiet', join('src', 'tests', f)], { cwd: root, stdio: 'inherit' });
  if (r.error && r.error.code === 'ENOENT') {
    console.error('k6 tidak ditemukan di PATH. Install: https://grafana.com/docs/k6/latest/set-up/install-k6/');
    process.exit(127);
  }
  rows.push({ f, pass: r.status === 0 });
  if (r.status !== 0 && bail) break;
}

console.log('\n================ RINGKASAN ================');
for (const r of rows) console.log(`${r.pass ? 'PASS' : 'FAIL'}  ${r.f}`);
const bad = rows.filter((r) => !r.pass).length;
console.log(`\nTotal: ${rows.length} | Lulus: ${rows.length - bad} | Gagal: ${bad}`);
process.exit(bad === 0 ? 0 : 1);
