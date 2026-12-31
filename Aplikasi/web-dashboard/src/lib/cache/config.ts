import { Helper } from '#lib/helper/helper.sever.ts';

export class ConfigCache {
  static CoreApiUrl = Helper.AddSlashAtSeparation(['http:/', '127.0.0.1', '8080', 'api/v1']);
  static BotWhatsapp = Helper.AddSlashAtSeparation(['http:/', '127.0.0.1', '8082', 'aplikasi-bot']);
}
