#!/usr/bin/env bash
set -euo pipefail

k6 run auth_session/post.ts
k6 run bot_sessions/post.ts
k6 run chat_entities/post.ts
k6 run consent_log/post.ts
k6 run media/post.ts
k6 run messages/post.ts
k6 run model_rate_limit/post.ts
k6 run privacy_relation_exclusion/post.ts
k6 run scheduled_chat/post.ts
k6 run transaction/post.ts
k6 run users/post.ts
k6 run user_ai_credentials/post.ts
k6 run user_constraint_ai_prompt/post.ts
k6 run user_model_preference/post.ts
k6 run user_preffered_chat_type/post.ts
k6 run user_preffered_relation_type/post.ts
k6 run user_settings/post.ts