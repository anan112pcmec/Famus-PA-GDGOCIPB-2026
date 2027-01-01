import {
  RelasiBlueprint,
  type RelasiCategory,
  type RelasiSort,
  type RelasiViewState,
} from './blueprint';

export class RelasiPageState {
  blueprint = new RelasiBlueprint();
  view = $state<RelasiViewState>({
    activeCategory: 'Kontak',
    searchQuery: '',
    sort: 'aktif',
  });

  setCategory(category: RelasiCategory) {
    this.view.activeCategory = category;
  }

  setSort(sort: RelasiSort) {
    this.view.sort = sort;
  }
}
