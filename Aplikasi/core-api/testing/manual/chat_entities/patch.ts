// k6 run chat_entities/patch.ts

import http from "k6/http";
import { chatEntity } from "./object.ts";

export default function () {
  const r = http.patch("http://localhost:8080/api/v1/chat-entities", JSON.stringify(chatEntity), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}