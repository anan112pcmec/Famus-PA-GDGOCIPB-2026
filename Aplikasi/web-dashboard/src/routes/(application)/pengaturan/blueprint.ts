export type SensitivityLevel = 'Rendah' | 'Sedang' | 'Tinggi';

export interface WeightItem {
  key: string;
  value: number;
}

export interface PengaturanFormState {
  displayName: string;
  email: string;
  phone: string;
  izinFoto: boolean;
  izinVideo: boolean;
  izinDokumen: boolean;
  izinRekaman: boolean;
  catatTransaksi: boolean;
  sensitivity: SensitivityLevel;
  chatWeights: WeightItem[];
  relationWeights: WeightItem[];
}

export class PengaturanBlueprint {
  readonly sensitivityLevels: SensitivityLevel[] = ['Rendah', 'Sedang', 'Tinggi'];

  createDefaults(email: string, phone: string): PengaturanFormState {
    return {
      displayName: '',
      email,
      phone,
      izinFoto: false,
      izinVideo: false,
      izinDokumen: false,
      izinRekaman: false,
      catatTransaksi: false,
      sensitivity: 'Sedang',
      chatWeights: [],
      relationWeights: [],
    };
  }

  sumWeights(items: WeightItem[]): number {
    return items.reduce(
      (acc, item) => acc + (Number.isFinite(item.value) ? Number(item.value) : 0),
      0,
    );
  }
}
