// k6 run media/get.ts
// GET -> dapat media_url -> buka media_url buat mastiin file kebaca

import http from "k6/http";
import { media, field } from "./object.ts";

const query = Object.entries(media)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/media/objects?${query}`);
  console.log("GET", r.status, r.body);

  const url = field(r.body, "media_url");
  if (!url) return;

  const view = http.get(url, { responseType: "binary" });
  console.log("media_url", view.status, view.headers["Content-Type"], (view.body as ArrayBuffer).byteLength, "bytes");
  console.log("buka di browser:", url);
}