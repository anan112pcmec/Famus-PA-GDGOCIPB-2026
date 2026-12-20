// k6 run bot_sessions/patch.ts

import http from "k6/http";
import { botSession } from "./object.ts";

export default function () {
  const r = http.patch("http://localhost:8080/api/v1/bot-sessions", JSON.stringify(botSession), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}