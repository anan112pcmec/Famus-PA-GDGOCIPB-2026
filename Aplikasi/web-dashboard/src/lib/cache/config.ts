import { Helper } from '#lib/helper/helper.sever.ts';

export class ConfigCache {
  static CoreApiUrl = Helper.AddSlashAtSeparation(['http:/', 'localhost:8080', 'api/v1']);
  static BotWhatsapp = Helper.AddSlashAtSeparation(['http:/', '127.0.0.1', '8082', 'aplikasi-bot']);
  static ServerHashKey = '7b8c9d0e1f2a3b4c5d6e7f8091a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4';
}
