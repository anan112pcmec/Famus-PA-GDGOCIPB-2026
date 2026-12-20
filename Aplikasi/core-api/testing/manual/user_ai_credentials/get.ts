// k6 run user_ai_credentials/get.ts
import http from "k6/http";
import { userAICredential } from "./object.ts";

const BASE64_CHARS =
  "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";

function base64ToUint8(b64: string): Uint8Array {
  const clean = b64.replace(/[^A-Za-z0-9+/=]/g, "");
  const out: number[] = [];

  for (let i = 0; i < clean.length; i += 4) {
    const c0 = BASE64_CHARS.indexOf(clean[i]);
    const c1 = BASE64_CHARS.indexOf(clean[i + 1]);
    const ch2 = clean[i + 2];
    const ch3 = clean[i + 3];

    const c2 = ch2 === "=" ? 0 : BASE64_CHARS.indexOf(ch2);
    const c3 = ch3 === "=" ? 0 : BASE64_CHARS.indexOf(ch3);

    const b0 = (c0 << 2) | (c1 >> 4);
    const b1 = ((c1 & 0x0f) << 4) | (c2 >> 2);
    const b2 = ((c2 & 0x03) << 6) | c3;

    out.push(b0);
    if (ch2 !== "=") out.push(b1);
    if (ch3 !== "=") out.push(b2);
  }

  return new Uint8Array(out);
}

function uint8ToUtf8(bytes: Uint8Array): string {
  let out = "";
  let i = 0;

  while (i < bytes.length) {
    const b0 = bytes[i++];

    if (b0 < 0x80) {
      out += String.fromCharCode(b0);
    } else if (b0 < 0xe0 && i < bytes.length) {
      const b1 = bytes[i++];
      out += String.fromCharCode(((b0 & 0x1f) << 6) | (b1 & 0x3f));
    } else if (i + 1 < bytes.length) {
      const b1 = bytes[i++];
      const b2 = bytes[i++];
      out += String.fromCharCode(
        ((b0 & 0x0f) << 12) | ((b1 & 0x3f) << 6) | (b2 & 0x3f)
      );
    }
  }

  return out;
}

const { gemini_api_key_enc, ...filter } = userAICredential;

const query = Object.entries(filter)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(
    ([k, v]) =>
      `${k}=${encodeURIComponent(
        typeof v === "object" && !Array.isArray(v) ? JSON.stringify(v) : String(v)
      )}`
  )
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/user-ai-credentials?${query}`);
  console.log(r.status, r.body);

  if (typeof r.body === "string" && r.body) {
    const res = JSON.parse(r.body) as {
      response_payload?: Array<{
        gemini_api_key_enc?: string | null;
      }>;
    };

    const encBase64 = res.response_payload?.[0]?.gemini_api_key_enc;
    if (encBase64) {
      const plainKey = uint8ToUtf8(base64ToUint8(encBase64));
      console.log("Decrypted key:", plainKey);
    }
  }
}