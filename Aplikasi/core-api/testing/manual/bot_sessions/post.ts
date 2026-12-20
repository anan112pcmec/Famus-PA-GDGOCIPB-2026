// k6 run bot_sessions/post.ts

import http from "k6/http";
import { botSession } from "./object.ts";

export default function () {
  const r = http.post("http://localhost:8080/api/v1/bot-sessions", JSON.stringify(botSession), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}