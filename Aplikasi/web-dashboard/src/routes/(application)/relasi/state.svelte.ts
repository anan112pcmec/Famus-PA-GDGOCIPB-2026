import { globalState } from '#lib/state/global.svelte';
import {
	RelasiBlueprint,
	type RelasiCategory,
	type RelasiEntry,
	type RelasiSort,
	type RelasiViewState,
	type RelationLabel
} from './blueprint';

export class RelasiPageState {
	blueprint = new RelasiBlueprint();
	view = $state<RelasiViewState>({
		activeCategory: 'Kontak',
		searchQuery: '',
		sort: 'aktif'
	});
	entries = $state<RelasiEntry[]>(this.blueprint.initialEntries.map((item) => ({ ...item })));

	get visibleEntries() {
		return this.blueprint.getVisibleEntries(this.entries, this.view);
	}

	setCategory(category: RelasiCategory) {
		this.view.activeCategory = category;
	}

	setSort(sort: RelasiSort) {
		this.view.sort = sort;
	}

	updateLabel(entry: RelasiEntry, label: RelationLabel) {
		this.blueprint.setLabel(entry, label);
		globalState.showToast(`Label ${entry.name} diubah ke ${label}`);
	}

	toggleMonitored(entry: RelasiEntry) {
		this.blueprint.toggleMonitored(entry);
		globalState.showToast(
			entry.monitored ? `${entry.name} kembali diawasi` : `${entry.name} dikecualikan`
		);
	}
}
