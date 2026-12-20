// k6 run user_ai_credentials/patch.ts

import http from "k6/http";
import { userAICredential } from "./object.ts";

export default function () {
  const r = http.patch("http://localhost:8080/api/v1/user-ai-credentials", JSON.stringify(userAICredential), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}