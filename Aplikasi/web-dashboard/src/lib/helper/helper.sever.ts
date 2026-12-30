export class Helper {
  static EnvLoadOr = (key: string, fallback = ''): string => {
    const proc = (globalThis as { process?: { env?: Record<string, string | undefined> } }).process;
    const val = proc?.env?.[key];
    return val ?? fallback;
  };

  static CombineRepetitive = (
    f: (i: string, r: string) => string,
    rp: string,
    p: string[],
  ): string => {
    var kata: string = '';
    for (const d of p) {
      kata += f(d, rp);
    }

    return kata;
  };
}
