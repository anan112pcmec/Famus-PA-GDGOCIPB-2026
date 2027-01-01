export type RelasiCategory = 'Kontak' | 'Grup' | 'Komunitas';
export type RelasiSort = 'aktif' | 'tidak_aktif';
export type RelationLabel =
  'FRIEND' | 'FAMILY' | 'PARTNER' | 'WORK_PARTNER' | 'PRODUCTIVE' | 'TRANSACTIONAL' | 'UNKNOWN';

export interface RelasiViewState {
  activeCategory: RelasiCategory;
  searchQuery: string;
  sort: RelasiSort;
}

export class RelasiBlueprint {
  readonly categories: RelasiCategory[] = ['Kontak', 'Grup', 'Komunitas'];
  readonly labels: RelationLabel[] = [
    'FRIEND',
    'FAMILY',
    'PARTNER',
    'WORK_PARTNER',
    'PRODUCTIVE',
    'TRANSACTIONAL',
    'UNKNOWN',
  ];
}
