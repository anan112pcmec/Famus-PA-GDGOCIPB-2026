// Client HTTP tipis ke Message-Processor-API.
// Dev: /api diproxy oleh Vite (lihat vite.config.ts). Prod: arahkan lewat reverse proxy.
const BASE = '/api/v1';

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
	const res = await fetch(`${BASE}${path}`, {
		credentials: 'include',
		...init,
		headers: { 'Content-Type': 'application/json', ...init.headers }
	});
	if (!res.ok) throw new ApiError(res.status, await res.text());
	return res.status === 204 ? (undefined as T) : ((await res.json()) as T);
}
