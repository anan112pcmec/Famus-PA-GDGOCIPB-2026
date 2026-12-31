import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
  CORE_API_SCHEME: { public: true },
  CORE_API_DOMAIN: { public: true },
  CORE_API_PORT: { public: true },
  CORE_API_URL: { public: true },
  BOT_WHATSAPP_SCHEME: { public: true },
  BOT_WHATSAPP_DOMAIN: { public: true },
  BOT_WHATSAPP_PORT: { public: true },
  BOT_WHATSAPP_URL: { public: true },
});
