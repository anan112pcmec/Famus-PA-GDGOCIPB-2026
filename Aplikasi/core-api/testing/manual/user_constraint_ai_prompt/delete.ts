// k6 run user_constraint_ai_prompt/delete.ts

import http from "k6/http";
import { userCustomAIPrompt } from "./object.ts";

export default function () {
  const r = http.del("http://localhost:8080/api/v1/user-custom-ai-prompts", JSON.stringify(userCustomAIPrompt), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}