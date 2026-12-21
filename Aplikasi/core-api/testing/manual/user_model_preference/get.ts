// k6 run user_model_preference/get.ts

import http from "k6/http";
import { userModelPreference } from "./object.ts";

const query = Object.entries(userModelPreference)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/user-model-preference?${query}`);
  console.log(r.status, r.body);
}