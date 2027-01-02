export namespace MediaCache {
  export type Category = 'IMAGES' | 'AUDIO' | 'VIDEO' | 'DOCUMENTS' | 'UNKNOWN';

  export type KnownCategory = Exclude<Category, 'UNKNOWN'>;

  export const CACHE_MEDIA_TYPE: Record<KnownCategory, ReadonlySet<string>> = {
    IMAGES: new Set([
      '.jpg',
      '.jpeg',
      '.png',
      '.webp', // sticker & gambar WA
      '.gif',
      '.heic', // kirim via document dari iPhone
      '.heif',
    ]),
    AUDIO: new Set([
      '.mp3',
      '.m4a',
      '.aac',
      '.ogg', // voice note WA
      '.opus', // voice note WA
      '.amr',
      '.wav',
    ]),
    VIDEO: new Set([
      '.mp4',
      '.3gp',
      '.mov', // dari iPhone
      '.mkv',
      '.webm',
    ]),
    DOCUMENTS: new Set([
      '.pdf',
      '.doc',
      '.docx',
      '.xls',
      '.xlsx',
      '.ppt',
      '.pptx',
      '.txt',
      '.csv',
      '.rtf',
      '.zip',
      '.rar',
    ]),
  };
}
