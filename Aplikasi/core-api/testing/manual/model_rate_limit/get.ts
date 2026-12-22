// k6 run model_rate_limit/get.ts

import http from "k6/http";
import { modelRateLimit } from "./object.ts";

const query = Object.entries(modelRateLimit)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/model_rate_limit?${query}`);
  console.log(r.status, r.body);
}