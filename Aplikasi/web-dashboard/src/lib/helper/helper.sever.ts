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
}
