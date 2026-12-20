// k6 run user_preffered_relation_type/delete.ts

import http from "k6/http";
import { userPreferredRelationType } from "./object.ts";

export default function () {
  const r = http.del("http://localhost:8080/api/v1/user-preferred-relation-types", JSON.stringify(userPreferredRelationType), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}