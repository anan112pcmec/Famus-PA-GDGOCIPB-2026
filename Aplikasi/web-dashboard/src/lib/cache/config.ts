import { Helper } from '#lib/helper/helper.sever.ts';

export class ConfigCache {
  static CoreApiUrl = Helper.CombineRepetitive(Helper.EnvLoadOr, '', [
    'CORE_API_SCHEME',
    'CORE_API_DOMAIN',
    'CORE_API_PORT',
    'CORE_API_URL',
  ]);
  static BotWhatsapp = Helper.CombineRepetitive(Helper.EnvLoadOr, '', [
    'BOT_WHATSAPP_SCHEME',
    'BOT_WHATSAPP_DOMAIN',
    'BOT_WHATSAPP_PORT',
    'BOT_WHATSAPP_URL',
  ]);
}
