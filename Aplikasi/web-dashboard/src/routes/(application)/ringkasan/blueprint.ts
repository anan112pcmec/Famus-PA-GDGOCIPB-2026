export type RingkasanPeriod = 'Hari ini' | '7 hari' | '30 hari';
export type ImportantSort = 'skor' | 'terbaru' | 'urgent';

export interface RingkasanViewState {
  period: RingkasanPeriod;
  sort: ImportantSort;
}

export class RingkasanBlueprint {
  readonly periods: RingkasanPeriod[] = ['Hari ini', '7 hari', '30 hari'];

  setPeriod(state: RingkasanViewState, period: RingkasanPeriod) {
    state.period = period;
  }

  setSort(state: RingkasanViewState, sort: ImportantSort) {
    state.sort = sort;
  }
}
