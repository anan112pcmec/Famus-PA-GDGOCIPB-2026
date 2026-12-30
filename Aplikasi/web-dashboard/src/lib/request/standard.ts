import { ConfigCache } from '#lib/cache/config.ts';

export namespace Request {
  export class ApiResponse<T = unknown> {
    public services!: string | null;
    public pesan!: string | null;
    public response_payload!: T | null;
  }

  export const BuildUrl = (e: string): string => {
    return ConfigCache.CoreApiUrl + e;
  };

  const ZERO_UUID = '00000000-0000-0000-0000-000000000000';

  export async function SendJsonRequest<T = unknown>(
    method: string,
    url: string,
    body?: unknown,
    limit?: number,
    fetchFn: typeof fetch = fetch,
  ): Promise<{ status: number; out: T[] }> {
    const upperMethod = method.toUpperCase();
    const isGet = upperMethod === 'GET';

    let targetUrl = url;
    let reqBody: BodyInit | undefined;

    if (isGet) {
      let parsed: URL;
      try {
        parsed = new URL(url);
      } catch (err) {
        console.error(`[SendJSONRequest] ${upperMethod} ${url} | parse url error:`, err);
        return { status: 500, out: [] };
      }

      const q = parsed.searchParams;

      if (body !== undefined && body !== null) {
        let plainObj: Record<string, unknown> | null = null;
        try {
          plainObj = JSON.parse(JSON.stringify(body)) as Record<string, unknown>;
        } catch (err) {
          console.error(
            `[SendJSONRequest] ${upperMethod} ${url} | marshal/decode query body error:`,
            err,
          );
          return { status: 400, out: [] };
        }

        if (plainObj && typeof plainObj === 'object' && !Array.isArray(plainObj)) {
          for (const [k, v] of Object.entries(plainObj)) {
            if (v === null || v === undefined) continue;

            if (typeof v === 'string') {
              if (v === '' || v === ZERO_UUID) continue;
              q.set(k, v);
            } else if (typeof v === 'boolean' || typeof v === 'number') {
              q.set(k, String(v));
            } else if (Array.isArray(v)) {
              const vals: string[] = [];
              for (const item of v) {
                if (item === null || item === undefined) continue;
                if (typeof item === 'string') {
                  if (item !== '') vals.push(item);
                } else if (typeof item === 'boolean' || typeof item === 'number') {
                  vals.push(String(item));
                } else {
                  const encoded = JSON.stringify(item);
                  if (encoded) vals.push(encoded);
                }
              }
              if (vals.length > 0) {
                q.delete(k);
                for (const item of vals) q.append(k, item);
              }
            } else {
              const encoded = JSON.stringify(v);
              if (encoded) q.set(k, encoded);
            }
          }
        }
      }

      q.set('limit', String(limit ?? 0));
      targetUrl = parsed.toString();
    } else if (body !== undefined) {
      try {
        reqBody = JSON.stringify(body);
      } catch (err) {
        console.error(`[SendJSONRequest] ${upperMethod} ${url} | marshal body error:`, err);
        return { status: 400, out: [] };
      }
    }

    const headers = new Headers();
    if (!isGet && reqBody !== undefined) {
      headers.set('Content-Type', 'application/json');
    }

    let resp: Response;
    try {
      resp = await fetchFn(targetUrl, {
        method: upperMethod,
        headers,
        body: reqBody,
      });
    } catch (err) {
      console.error(`[SendJSONRequest] ${upperMethod} ${targetUrl} | do request error:`, err);
      return { status: 502, out: [] };
    }

    if (resp.status < 200 || resp.status >= 300) {
      const errText = await resp.text().catch(() => '');
      console.error(
        `[SendJSONRequest] ${upperMethod} ${targetUrl} | status=${resp.status} | body=${errText.slice(0, 4096).trim()}`,
      );
      return { status: resp.status, out: [] };
    }

    if (resp.status === 204) {
      return { status: resp.status, out: [] };
    }

    let envelope: ApiResponse<T[]>;
    try {
      envelope = (await resp.json()) as ApiResponse<T[]>;
    } catch (err) {
      console.error(
        `[SendJSONRequest] ${upperMethod} ${targetUrl} | status=${resp.status} | decode envelope error:`,
        err,
      );
      return { status: 422, out: [] };
    }

    const out = Array.isArray(envelope.response_payload) ? envelope.response_payload : [];
    return { status: resp.status, out };
  }
}
