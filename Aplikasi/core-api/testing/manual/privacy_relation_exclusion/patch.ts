// k6 run privacy_relation_exclusion/patch.ts

import http from "k6/http";
import { privacyRelationExclusion } from "./object.ts";

export default function () {
  const r = http.patch("http://localhost:8080/api/v1/privacy-relation-exclusions", JSON.stringify(privacyRelationExclusion), { headers: { "Content-Type": "application/json" } });
  console.log(r.status, r.body);
}