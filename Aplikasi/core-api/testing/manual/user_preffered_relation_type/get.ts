// k6 run user_preffered_relation_type/get.ts

import http from "k6/http";
import { userPreferredRelationType } from "./object.ts";

const query = Object.entries(userPreferredRelationType)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(typeof v === "object" && !Array.isArray(v) ? JSON.stringify(v) : String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/user-preferred-relation-types?${query}`);
  console.log(r.status, r.body);
}