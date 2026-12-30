export type KeuanganPeriod = 'Minggu ini' | 'Bulan ini' | 'Pilih periode';
export type FlowFilter = 'semua' | 'in' | 'out';

export interface TransactionItem {
	id: string;
	name: string;
	roomId: string;
	type: 'in' | 'out';
	amountLabel: string;
	bubbleText: string;
	meta: string;
}

export interface KeuanganViewState {
	period: KeuanganPeriod;
	flowFilter: FlowFilter;
	searchQuery: string;
}

export class KeuanganBlueprint {
	readonly periods: KeuanganPeriod[] = ['Minggu ini', 'Bulan ini', 'Pilih periode'];
	readonly incomeClipPath = 'polygon(50.0% 0.0%,56.8% 0.5%,63.5% 1.9%,70.0% 4.2%,76.1% 7.3%,81.7% 11.3%,86.6% 16.0%,90.9% 21.3%,94.5% 27.2%,97.2% 33.5%,99.0% 40.1%,99.9% 46.9%,99.9% 53.7%,98.9% 60.5%,97.0% 67.1%,94.2% 73.3%,90.6% 79.2%,86.3% 84.4%,81.2% 89.1%,75.6% 93.0%,69.5% 96.1%,63.0% 98.3%,56.3% 99.6%,49.4% 100.0%,42.6% 99.4%,35.9% 98.0%,29.5% 95.6%,23.5% 92.4%,17.9% 88.3%,13.0% 83.6%,8.7% 78.2%,5.3% 72.3%,2.6% 66.0%,0.9% 59.4%,19.5% 55.8%,20.6% 59.9%,22.3% 63.8%,24.4% 67.5%,27.0% 70.8%,30.1% 73.8%,33.5% 76.3%,37.3% 78.3%,41.3% 79.7%,45.4% 80.7%,49.6% 81.0%,53.9% 80.8%,58.1% 79.9%,62.1% 78.6%,65.9% 76.6%,69.3% 74.2%,72.5% 71.3%,75.2% 68.1%,77.4% 64.5%,79.1% 60.6%,80.3% 56.5%,80.9% 52.3%,80.9% 48.1%,80.4% 43.8%,79.3% 39.7%,77.6% 35.8%,75.4% 32.2%,72.7% 28.9%,69.6% 26.0%,66.2% 23.5%,62.4% 21.6%,58.4% 20.2%,54.2% 19.3%,50.0% 19.0%)';
	readonly expenseClipPath = 'polygon(0.9% 59.4%,0.1% 52.7%,0.2% 45.9%,1.2% 39.2%,3.1% 32.7%,5.8% 26.6%,9.4% 20.8%,13.7% 15.6%,18.7% 11.0%,24.2% 7.1%,30.3% 4.1%,36.6% 1.8%,43.3% 0.5%,50.0% 0.0%,50.0% 19.0%,45.8% 19.3%,41.7% 20.1%,37.8% 21.5%,34.0% 23.4%,30.6% 25.8%,27.5% 28.7%,24.8% 31.9%,22.6% 35.5%,20.9% 39.3%,19.7% 43.3%,19.1% 47.5%,19.0% 51.6%,19.5% 55.8%)';

	readonly transactions: TransactionItem[] = [
		{
			id: 'tx-1',
			name: 'Raka',
			roomId: 'k7',
			type: 'in',
			amountLabel: '+ Rp1.250.000',
			bubbleText: 'Udah aku transfer 1.250.000 ya',
			meta: '10 Des · teks chat'
		},
		{
			id: 'tx-2',
			name: 'Toko Sinar',
			roomId: 'k13',
			type: 'out',
			amountLabel: '− Rp180.000',
			bubbleText: 'Totalnya 180rb ya kak',
			meta: '12 Des · teks chat'
		},
		{
			id: 'tx-3',
			name: 'Kurir',
			roomId: 'k20',
			type: 'out',
			amountLabel: '− Rp50.000',
			bubbleText: 'Ongkir COD 50rb, sudah diterima',
			meta: '9 Des · teks chat'
		},
		{
			id: 'tx-4',
			name: 'Ibu',
			roomId: 'k10',
			type: 'out',
			amountLabel: '− Rp250.000',
			bubbleText: '[Foto] struk-belanja.jpg',
			meta: '8 Des · foto struk'
		}
	];

	getFilteredTransactions(state: KeuanganViewState): TransactionItem[] {
		const q = state.searchQuery.trim().toLowerCase();
		return this.transactions.filter((tx) => {
			if (state.flowFilter !== 'semua' && tx.type !== state.flowFilter) return false;
			if (q && !`${tx.name} ${tx.bubbleText}`.toLowerCase().includes(q)) return false;
			return true;
		});
	}

	setFilter(state: KeuanganViewState, filter: FlowFilter) {
		state.flowFilter = filter;
	}

	setPeriod(state: KeuanganViewState, period: KeuanganPeriod) {
		state.period = period;
	}
}
