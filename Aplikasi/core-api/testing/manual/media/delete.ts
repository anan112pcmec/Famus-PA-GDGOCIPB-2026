// k6 run media/delete.ts

import http from "k6/http";
import { media } from "./object.ts";

export default function () {
  const r = http.del("http://localhost:8080/api/v1/media/objects", JSON.stringify(media), { headers: { "Content-Type": "application/json" } });
  console.log("DELETE", r.status, r.body);
}