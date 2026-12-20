import { check } from 'k6';
import { api, firstRow, expectStatus, same, logError } from './http.ts';
import { TARGETS } from './targets.ts';
import type { Json } from './types.ts';

const CREATED = [200, 201];
const OK = [200];

// User induk: POST -> GET (ambil id). Dihapus lagi di akhir (cascade ke semua data turunan).
function createUser(): string | null {
  const t = TARGETS['users'];
  const body = t.post('');
  if (!expectStatus(api('POST', t.path, body), CREATED, 'fixture POST /users')) return null;
  const row = firstRow(api('GET', t.path, t.find!('', body)));
  if (!row || !row.id) {
    logError('fixture GET /users: id user tidak ditemukan');
    return null;
  }
  return String(row.id);
}

// POST -> GET -> PATCH (id dari GET) -> GET -> DELETE (id dari GET)
export function runFlow(name: string): void {
  const t = TARGETS[name];
  const isUsers = name === 'users';

  const userId = isUsers ? '' : createUser();
  if (userId === null) return;

  let ownerId: string | null = userId || null; // user yang harus dibersihkan kalau flow berhenti di tengah
  try {
    // 1. POST
    const body = t.post(userId);
    if (!expectStatus(api('POST', t.path, body), CREATED, `${name} POST`)) return;

    // 2. GET -> ambil id
    const query = t.find ? t.find(userId, body) : { user_id: userId };
    const row = firstRow(api('GET', t.path, query));
    
   const ok = check1(row !== null && (Array.isArray(t.key) ? (row[t.key[0]] !== undefined && row[t.key[0]] !== null) || (row[t.key[1]] !== undefined && row[t.key[1]] !== null) : row[t.key] !== undefined && row[t.key] !== null), `${name} GET: ${Array.isArray(t.key) ? `${t.key[0]} / ${t.key[1]}` : t.key} ditemukan`);
    if (!ok || !row) return;
    const key: Json = Array.isArray(t.key) ? { [t.key[0]]: row[t.key[0]], [t.key[1]]: row[t.key[1]] } : { [t.key]: row[t.key] };
    if (isUsers) ownerId = String(row.id);

    // 3. PATCH pakai id dari GET
    if (!expectStatus(api('PATCH', t.path, { ...key, ...t.patch }), OK, `${name} PATCH`)) return;

    // 4. GET lagi, pastikan perubahan masuk
    const after = firstRow(api('GET', t.path, query));
    check1(after !== null, `${name} GET setelah PATCH: data ada`);
    for (const f of t.verify ?? Object.keys(t.patch)) {
      check1(!!after && same(t.patch[f], after[f]), `${name} GET setelah PATCH: ${f} berubah`);
    }

    // 5. DELETE pakai id dari GET
    if (expectStatus(api('DELETE', t.path, key), OK, `${name} DELETE`) && isUsers) ownerId = null;
  } finally {
    if (ownerId) api('DELETE', '/users', { id: ownerId });
  }
}

function check1(cond: boolean, label: string): boolean {
  const ok = check(null, { [label]: () => cond });
  if (!ok) logError(`${label} gagal`);
  return ok;
}
