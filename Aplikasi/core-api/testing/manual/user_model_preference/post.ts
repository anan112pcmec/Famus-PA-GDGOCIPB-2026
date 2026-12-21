// k6 run user_model_preference/post.ts

import http from "k6/http";
import { userModelPreference } from "./object.ts";

export default function () {
  const r = http.post("http://localhost:8080/api/v1/user-model-preference", JSON.stringify(userModelPreference), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}