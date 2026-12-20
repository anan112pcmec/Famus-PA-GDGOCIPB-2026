// k6 run transaction/delete.ts

import http from "k6/http";
import { transaction } from "./object.ts";

export default function () {
  const r = http.del("http://localhost:8080/api/v1/transactions", JSON.stringify(transaction), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}