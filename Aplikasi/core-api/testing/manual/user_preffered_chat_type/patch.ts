// k6 run user_preffered_chat_type/patch.ts

import http from "k6/http";
import { userPreferredChatType } from "./object.ts";

export default function () {
  const r = http.patch("http://localhost:8080/api/v1/user-preferred-chat-types", JSON.stringify(userPreferredChatType), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}