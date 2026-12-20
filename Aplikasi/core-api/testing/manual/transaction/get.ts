// k6 run transaction/get.ts

import http from "k6/http";
import { transaction } from "./object.ts";

const query = Object.entries(transaction)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(typeof v === "object" && !Array.isArray(v) ? JSON.stringify(v) : String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/transactions?${query}`);
  console.log(r.status, r.body);
}