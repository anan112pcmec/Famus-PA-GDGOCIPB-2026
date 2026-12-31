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
}
