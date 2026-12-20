// k6 run user_constraint_ai_prompt/get.ts 

import http from "k6/http";
import { userCustomAIPrompt } from "./object.ts";

const query = Object.entries(userCustomAIPrompt)
  .filter(([, v]) => v !== undefined && v !== null)
  .map(([k, v]) => `${k}=${encodeURIComponent(typeof v === "object" && !Array.isArray(v) ? JSON.stringify(v) : String(v))}`)
  .join("&");

export default function () {
  const r = http.get(`http://localhost:8080/api/v1/user-custom-ai-prompts?${query}`);
  console.log(r.status, r.body);
}