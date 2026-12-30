import { globalState } from '$lib/state/global.svelte';
import {
	KeuanganBlueprint,
	type FlowFilter,
	type KeuanganPeriod,
	type KeuanganViewState
} from './blueprint';

export class KeuanganPageState {
	blueprint = new KeuanganBlueprint();
	view = $state<KeuanganViewState>({
		period: 'Minggu ini',
		flowFilter: 'semua',
		searchQuery: ''
	});

	get visibleTransactions() {
		return this.blueprint.getFilteredTransactions(this.view);
	}

	setPeriod(period: KeuanganPeriod) {
		this.blueprint.setPeriod(this.view, period);
		globalState.showToast(`Periode keuangan: ${period}`);
	}

	setFilter(filter: FlowFilter) {
		this.blueprint.setFilter(this.view, filter);
	}
}
