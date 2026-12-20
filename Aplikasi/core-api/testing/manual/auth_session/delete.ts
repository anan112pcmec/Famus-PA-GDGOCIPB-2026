// k6 run auth_session/delete.ts

import http from "k6/http";
import { authSession } from "./object.ts";

export default function () {
  const r = http.del("http://localhost:8080/api/v1/auth-sessions", JSON.stringify(authSession), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}