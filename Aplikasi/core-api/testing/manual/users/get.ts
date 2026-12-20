// k6 run users/get.ts

import http from "k6/http";
import { users } from "./object.ts";

const query = Object.entries(users)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(typeof v === "object" && !Array.isArray(v) ? JSON.stringify(v) : String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/users?${query}`);
  console.log(r.status, r.body);
}