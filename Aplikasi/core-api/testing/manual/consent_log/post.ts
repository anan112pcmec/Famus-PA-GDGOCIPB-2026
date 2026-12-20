// k6 run consent_log/post.ts 

import http from "k6/http";
import { consentLog } from "./object.ts";

export default function () {
  const r = http.post("http://localhost:8080/api/v1/consent-logs", JSON.stringify(consentLog), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}