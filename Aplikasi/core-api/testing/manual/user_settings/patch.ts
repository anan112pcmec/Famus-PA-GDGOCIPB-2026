// k6 run user_settings/patch.ts
import http from "k6/http";
import { userSetting } from "./object.ts";

export default function () {
  const r = http.patch("http://localhost:8080/api/v1/user-settings", JSON.stringify(userSetting), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}