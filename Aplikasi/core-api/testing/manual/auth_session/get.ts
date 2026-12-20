// k6 run auth_session/get.ts

import http from "k6/http";
import { authSession } from "./object.ts";

const query = Object.entries(authSession)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(typeof v === "object" && !Array.isArray(v) ? JSON.stringify(v) : String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/auth-sessions?${query}`);
  console.log(r.status, r.body);
}