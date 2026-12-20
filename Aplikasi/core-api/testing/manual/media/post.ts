// k6 run media/post.ts
// POST -> dapat presigned_url -> PUT foto.png ke presigned_url

import http from "k6/http";
import { media, field } from "./object.ts";

const file = open("media/foto.png", "b");

function getPresignedUrl(body: string | ArrayBuffer | null): string | undefined {
  if (typeof body !== "string" || !body) {
    return undefined;
  }

  let raw: unknown;
  try {
    const parsed = JSON.parse(body);
    raw = parsed?.response_payload?.presigned_url;
  } catch {
    raw = undefined;
  }

  if (typeof raw !== "string" && typeof field === "function") {
    raw = field(body, "response_payload.presigned_url");
  }

  if (typeof raw !== "string" || !raw) {
    return undefined;
  }

  return raw.replace(/\\u0026/g, "&");
}

export default function () {
  const r = http.post(
    "http://localhost:8080/api/v1/media/objects",
    JSON.stringify(media),
    { headers: { "Content-Type": "application/json" } }
  );
  console.log("POST", r.status, r.body);

  const url = getPresignedUrl(r.body);
  if (!url) {
    console.error("presigned_url missing in response:", r.body);
    return;
  }

  const up = http.put(url, file, {
    headers: { "Content-Type": "image/png" },
  });
  console.log("PUT upload", up.status);
}