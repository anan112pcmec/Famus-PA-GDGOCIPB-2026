// k6 run messages/get.ts

import http from "k6/http";
import { message } from "./object.ts";

const { media, ...filter } = message; // media tidak ikut di query

const query = Object.entries(filter)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/index/messages?${query}`);
  console.log(r.status, r.body);
}