// k6 run users/patch.ts

import http from "k6/http";
import { users } from "./object.ts";

export default function () {
  const r = http.patch("http://localhost:8080/api/v1/users", JSON.stringify(users), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}