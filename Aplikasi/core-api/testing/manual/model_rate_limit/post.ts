// k6 run model_rate_limit/post.ts

import http from "k6/http";
import { modelRateLimit } from "./object.ts";

export default function () {
  const r = http.post("http://localhost:8080/api/v1/model_rate_limit", JSON.stringify(modelRateLimit), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}