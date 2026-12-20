// k6 run messages/post.ts

import http from "k6/http";
import { message } from "./object.ts";

export default function () {
  const r = http.post("http://localhost:8080/api/v1/index/messages", JSON.stringify(message), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}