import { globalState } from '$lib/state/global.svelte';
import {
	RingkasanBlueprint,
	type ImportantSort,
	type RingkasanPeriod,
	type RingkasanViewState
} from './blueprint';

export class RingkasanPageState {
	blueprint = new RingkasanBlueprint();
	view = $state<RingkasanViewState>({
		period: 'Hari ini',
		sort: 'skor'
	});

	get sortedCards() {
		return this.blueprint.getSortedCards(this.view.sort);
	}

	setPeriod(period: RingkasanPeriod) {
		this.blueprint.setPeriod(this.view, period);
		globalState.showToast(`Menampilkan ringkasan: ${period}`);
	}

	setSort(sort: ImportantSort) {
		this.blueprint.setSort(this.view, sort);
	}

	openDisplaySettings() {
		globalState.showToast('Atur tampilan dashboard (prototipe)');
	}
}
