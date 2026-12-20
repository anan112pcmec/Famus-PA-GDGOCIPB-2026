// k6 run scheduled_chat/delete.ts

import http from "k6/http";
import { scheduledChat } from "./object.ts";

export default function () {
  const r = http.del("http://localhost:8080/api/v1/scheduled-chats", JSON.stringify(scheduledChat), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}