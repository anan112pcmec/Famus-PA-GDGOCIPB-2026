import http from 'k6/http';
import type { RefinedResponse, ResponseType } from 'k6/http';
import { check } from 'k6';
import { BASE_URL } from '../config.ts';
import type { Json } from './types.ts';

declare const console: { error(...args: unknown[]): void };
export const logError = (...args: unknown[]): void => console.error(...args);

type Res = RefinedResponse<ResponseType | undefined>;

export const rand = (): string => Math.random().toString(36).slice(2, 10);
export const digits = (n: number): string => {
  let s = '';
  for (let i = 0; i < n; i++) s += Math.floor(Math.random() * 10);
  return s;
};
// ISO tanpa milidetik supaya gampang dibandingkan dengan nilai dari DB
export const isoIn = (ms = 0): string => new Date(Math.floor((Date.now() + ms) / 1000) * 1000).toISOString();

// GET -> data di query string. Method lain -> data di body JSON.
export function api(method: 'POST' | 'GET' | 'PATCH' | 'DELETE', path: string, data: Json): Res {
  const params = { headers: { 'Content-Type': 'application/json' } };
  if (method === 'GET') {
    const q = Object.keys(data)
      .filter((k) => data[k] !== undefined && data[k] !== null)
      .map((k) => `${encodeURIComponent(k)}=${encodeURIComponent(String(data[k]))}`)
      .join('&');
    return http.get(BASE_URL + path + (q ? '?' + q : ''), params);
  }
  return http.request(method, BASE_URL + path, JSON.stringify(data), params);
}

// Ambil baris pertama dari respon GET (bisa [..], {data:[..]}, atau {data:{..}}).
export function firstRow(res: Res): Json | null {
  try {
    const j = res.json() as unknown;
    const d = j && !Array.isArray(j) && (j as Json).data !== undefined ? (j as Json).data : j;
    const row = Array.isArray(d) ? d[0] : d;
    return row && typeof row === 'object' ? (row as Json) : null;
  } catch (e) {
    return null;
  }
}

// Cek status; kalau gagal, tampilkan status + body supaya langsung kelihatan sebabnya.
export function expectStatus(res: Res, codes: number[], label: string): boolean {
  const ok = check(res, { [`${label} (${codes.join('/')})`]: (r) => codes.includes(r.status) });
  if (!ok) logError(`${label} gagal: ${res.status} ${res.body}`);
  return ok;
}

// Bandingkan nilai yang dikirim dengan nilai di DB (angka & waktu bisa beda format).
export function same(sent: unknown, got: unknown): boolean {
  if (typeof sent === 'number') return Number(got) === sent;
  if (typeof sent === 'string' && /^\d{4}-\d\d-\d\dT/.test(sent)) return Date.parse(String(got)) === Date.parse(sent);
  return String(got) === String(sent);
}
