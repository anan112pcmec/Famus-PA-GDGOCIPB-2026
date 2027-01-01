export type SensitivityLevel = 'Rendah' | 'Sedang' | 'Tinggi';

export interface WeightItem {
  key: string;
  value: number;
}

export interface RelationExclusion {
  relation: string;
  exclusion: boolean;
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
  relationExclusion: RelationExclusion[];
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
      relationExclusion: [
        {
          relation: 'FRIEND',
          exclusion: false,
        },
        {
          relation: 'FAMILY',
          exclusion: false,
        },
        {
          relation: 'PARTNER',
          exclusion: false,
        },
        {
          relation: 'WORK_PARTNER',
          exclusion: false,
        },
        {
          relation: 'PRODUCTIVE',
          exclusion: false,
        },
        {
          relation: 'TRANSACTIONAL',
          exclusion: false,
        },
        {
          relation: 'UNKNOWN',
          exclusion: false,
        },
      ],
    };
  }

  sumWeights(items: WeightItem[]): number {
    return items.reduce(
      (acc, item) => acc + (Number.isFinite(item.value) ? Number(item.value) : 0),
      0,
    );
  }
}
