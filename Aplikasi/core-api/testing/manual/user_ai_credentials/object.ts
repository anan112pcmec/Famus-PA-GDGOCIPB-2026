const BASE64_CHARS =
  "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";

function stringToBase64(str: string): string {
  let out = "";
  let i = 0;

  while (i < str.length) {
    const b0 = str.charCodeAt(i++);
    const hasB1 = i < str.length;
    const b1 = hasB1 ? str.charCodeAt(i++) : 0;
    const hasB2 = i < str.length;
    const b2 = hasB2 ? str.charCodeAt(i++) : 0;

    const c0 = b0 >> 2;
    const c1 = ((b0 & 0x03) << 4) | (b1 >> 4);
    const c2 = ((b1 & 0x0f) << 2) | (b2 >> 6);
    const c3 = b2 & 0x3f;

    out += BASE64_CHARS[c0];
    out += BASE64_CHARS[c1];
    out += hasB1 ? BASE64_CHARS[c2] : "=";
    out += hasB2 ? BASE64_CHARS[c3] : "=";
  }

  return out;
}

export interface UserAICredential {
  user_id: string | null;
  gemini_api_key_enc: string | null;
  tier: string | null;
  updated_at: string | null;
}

export const userAICredential: UserAICredential = {
  user_id: "01a29953-ec22-73dd-8dd1-7e4c74644093",
  gemini_api_key_enc: stringToBase64(
    "Kontol Lo"
  ),
  tier: null,
  updated_at: null,
};