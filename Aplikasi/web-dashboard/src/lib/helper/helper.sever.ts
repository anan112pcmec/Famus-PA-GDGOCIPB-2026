import { MediaCache } from '#lib/cache/media.ts';
import { v7 as uuidv7 } from 'uuid';

export class Helper {
  static GenerateUUID = (): string => {
    return uuidv7();
  };

  static AddSlashAtSeparation = (d: string[]): string => {
    var kata: string = '';
    d.forEach((val: string, index: number) => {
      if (index == 0) {
        kata += val;
      } else {
        kata += '/' + val;
      }
    });

    return kata.trimStart();
  };

  static isValidEmail = (email: string): boolean => {
    if (email.length === 0 || email.length > 254 || email.includes('..')) {
      return false;
    }

    const parts = email.split('@');
    if (parts.length !== 2) {
      return false;
    }

    const [local, domain] = parts;
    if (
      local.length === 0 ||
      local.length > 64 ||
      local.startsWith('.') ||
      local.endsWith('.') ||
      !/^[a-zA-Z0-9._%+-]+$/.test(local)
    ) {
      return false;
    }

    const labels = domain.split('.');
    if (labels.length < 2) {
      return false;
    }

    const tld = labels[labels.length - 1];
    if (!/^[a-zA-Z]{2,}$/.test(tld)) {
      return false;
    }

    return labels.every((label) => /^[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?$/.test(label));
  };

  static HashPasswordDeterministic = async (
    plain: string,
    passwordHashSecret: string,
  ): Promise<string> => {
    const encoder = new TextEncoder();

    const key = await crypto.subtle.importKey(
      'raw',
      encoder.encode(passwordHashSecret),
      { name: 'HMAC', hash: 'SHA-256' },
      false,
      ['sign'],
    );

    const signature = await crypto.subtle.sign('HMAC', key, encoder.encode(plain));

    return Array.from(new Uint8Array(signature))
      .map((byte) => byte.toString(16).padStart(2, '0'))
      .join('');
  };

  static getExtension = (filename: string): string => {
    const cleanName = filename.split(/[?#]/)[0] ?? '';
    const lastSlash = Math.max(cleanName.lastIndexOf('/'), cleanName.lastIndexOf('\\'));
    const baseName = lastSlash >= 0 ? cleanName.slice(lastSlash + 1) : cleanName;
    const dotIndex = baseName.lastIndexOf('.');

    // Hindari dotfile tanpa ekstensi seperti ".env" atau ".gitignore"
    if (dotIndex <= 0) return '';
    return baseName.slice(dotIndex).toLowerCase();
  };

  static GetMediaCategory = (filename: string): MediaCache.Category => {
    const ext = this.getExtension(filename);

    for (const [category, exts] of Object.entries(MediaCache.CACHE_MEDIA_TYPE) as [
      MediaCache.KnownCategory,
      ReadonlySet<string>,
    ][]) {
      if (exts.has(ext)) {
        return category;
      }
    }

    return 'UNKNOWN';
  };
}
