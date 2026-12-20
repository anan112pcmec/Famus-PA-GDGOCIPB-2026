// k6 run media/patch.ts
// PATCH (hapus lama + minta presigned_url baru) -> PUT suara.mp3 ke presigned_url baru

import http from "k6/http";
import { media, mediaBaru, field } from "./object.ts";

const file = open("media/suara.mp3", "b");


function getPresignedUrl(body: string | ArrayBuffer | null): string | undefined {
  if (typeof body !== "string" || !body) {
    return undefined;
  }

  let raw: unknown;
  try {
    const parsed = JSON.parse(body);
    const payload = parsed?.response_payload;

    if (Array.isArray(payload)) {
      // Ambil item yang punya presigned_url (biasanya di index 1 / item baru)
      const target = payload.find(
        (item) => typeof item?.presigned_url === "string" && item.presigned_url.length > 0
      );
      raw = target?.presigned_url;
    } else {
      raw = payload?.presigned_url;
    }
  } catch {
    raw = undefined;
  }

  if (typeof raw !== "string" && typeof field === "function") {
    raw = field(body, "response_payload.1.presigned_url") ?? field(body, "response_payload.presigned_url");
  }

  if (typeof raw !== "string" || !raw) {
    return undefined;
  }

  return raw.replace(/\\u0026/g, "&");
}

export default function () {
  const r = http.patch(
    "http://localhost:8080/api/v1/media/objects",
    JSON.stringify([media, mediaBaru]), // 0 = lama, 1 = baru
    { headers: { "Content-Type": "application/json" } }
  );
  console.log("PATCH", r.status, r.body);

  const url = getPresignedUrl(r.body);
  if (!url) {
    console.error("presigned_url missing in response:", r.body);
    return;
  }

  const up = http.put(url, file, {
    headers: { "Content-Type": "audio/mpeg" },
  });
  console.log("PUT upload", up.status);
}