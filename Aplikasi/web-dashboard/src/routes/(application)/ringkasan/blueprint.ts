export type RingkasanPeriod = 'Hari ini' | '7 hari' | '30 hari';
export type ImportantSort = 'skor' | 'terbaru' | 'urgent';

export interface ImportantChatCard {
	id: string;
	roomId: string;
	name: string;
	count: number;
	message: string;
	meta: string;
	urgent: boolean;
	timeLabel: string;
	cardBg: string;
	borderColor: string;
	badgeBg: string;
	badgeColor: string;
	metaColor: string;
	orderSkor: number;
	orderTerbaru: number;
	orderUrgent: number;
}

export interface KeyValueRow {
	label: string;
	value: string;
	valueColor?: string;
}

export interface BarMetric {
	label: string;
	count: number;
	percent: number;
	color: string;
}

export interface RingkasanViewState {
	period: RingkasanPeriod;
	sort: ImportantSort;
}

export class RingkasanBlueprint {
	readonly periods: RingkasanPeriod[] = ['Hari ini', '7 hari', '30 hari'];

	readonly importantCards: ImportantChatCard[] = [
		{
			id: 'c1',
			roomId: 'k1',
			name: 'Adik',
			count: 26,
			message: 'Tolong jemput sekarang, aku di Indomaret depan SMP 5',
			meta: 'FAMILY · ANCAMAN',
			urgent: true,
			timeLabel: '2 mnt lalu',
			cardBg: '#fee2e2',
			borderColor: '#b91c1c',
			badgeBg: '#b91c1c',
			badgeColor: '#fff',
			metaColor: '#991b1b',
			orderSkor: 1,
			orderTerbaru: 1,
			orderUrgent: 1
		},
		{
			id: 'c2',
			roomId: 'k5',
			name: 'Pak Danang',
			count: 4,
			message: 'Hari Ini kamu pindah ke divisi pembelian ya, saya tunggu pesetujuan kamu jika setuju katakan ya',
			meta: 'PRODUCTIVE · PEKERJAAN',
			urgent: true,
			timeLabel: '10 menit lalu',
			cardBg: '#fee2e2',
			borderColor: '#b91c1c',
			badgeBg: '#b91c1c',
			badgeColor: '#fff',
			metaColor: '#991b1b',
			orderSkor: 3,
			orderTerbaru: 2,
			orderUrgent: 2
		},
		{
			id: 'c3',
			roomId: 'k13',
			name: 'Client',
			count: 3,
			message: 'Bang hari ini ps ada yang kosong ga',
			meta: 'TRANSACTIONAL · TRANSAKSIONAL',
			urgent: true,
			timeLabel: '20 menit lalu',
			cardBg: '#fee2e2',
			borderColor: '#b91c1c',
			badgeBg: '#b91c1c',
			badgeColor: '#fff',
			metaColor: '#991b1b',
			orderSkor: 5,
			orderTerbaru: 3,
			orderUrgent: 3
		},
		{
			id: 'c4',
			roomId: 'k4',
			name: 'Dinda',
			count: 3,
			message: 'Dia bilang mau sebar foto aku, aku takut',
			meta: 'PARTNER · ANCAMAN',
			urgent: false,
			timeLabel: '35 menit lalu',
			cardBg: '#88e2a9',
			borderColor: '#116831',
			badgeBg: '#116831',
			badgeColor: '#fff',
			metaColor: '#14532d',
			orderSkor: 2,
			orderTerbaru: 4,
			orderUrgent: 4
		},
		{
			id: 'c5',
			roomId: 'k10',
			name: 'Ibu',
			count: 3,
			message: 'Kamu jarang pulang, ibu kangen',
			meta: 'FAMILY · CURHAT',
			urgent: false,
			timeLabel: '1 jam lalu',
			cardBg: '#b4efc9',
			borderColor: '#15803d',
			badgeBg: '#15803d',
			badgeColor: '#fff',
			metaColor: '#14532d',
			orderSkor: 6,
			orderTerbaru: 5,
			orderUrgent: 6
		},
		{
			id: 'c6',
			roomId: 'k7',
			name: 'Raka',
			count: 31,
			message: 'Bisa kirim sebelum jam 3?',
			meta: 'PRODUCTIVE · PEKERJAAN',
			urgent: false,
			timeLabel: '2 jam lalu',
			cardBg: '#9fe9ba',
			borderColor: '#137437',
			badgeBg: '#137437',
			badgeColor: '#fff',
			metaColor: '#14532d',
			orderSkor: 4,
			orderTerbaru: 6,
			orderUrgent: 5
		},
		{
			id: 'c7',
			roomId: 'k13',
			name: 'Toko Sinar',
			count: 3,
			message: 'Totalnya 180rb, ditunggu pembayarannya',
			meta: 'TRANSACTIONAL · TRANSAKSIONAL',
			urgent: false,
			timeLabel: '3 jam lalu',
			cardBg: '#c6f4d6',
			borderColor: '#7fd6a0',
			badgeBg: '#7fd6a0',
			badgeColor: '#14532d',
			metaColor: '#14532d',
			orderSkor: 7,
			orderTerbaru: 7,
			orderUrgent: 7
		},
		{
			id: 'c8',
			roomId: 'k19',
			name: 'Alumni 2025',
			count: 15,
			message: 'Dimas: Ada yang ikut reuni?',
			meta: 'FRIEND · BIASA',
			urgent: false,
			timeLabel: '4 jam lalu',
			cardBg: '#e2fbeb',
			borderColor: '#bfebcf',
			badgeBg: '#bfebcf',
			badgeColor: '#14532d',
			metaColor: '#14532d',
			orderSkor: 8,
			orderTerbaru: 8,
			orderUrgent: 8
		}
	];

	readonly mostActiveRows: KeyValueRow[] = [
		{ label: 'Kontak · Raka', value: '31 pesan' },
		{ label: 'Grup · Proyek KP', value: '24 pesan' },
		{ label: 'Komunitas · Alumni 2025', value: '15 pesan' },
		{ label: 'Jam paling ramai', value: '13.00–14.00' }
	];

	readonly assistantActivityRows: KeyValueRow[] = [
		{ label: 'Dibalas persona saat tidak aktif', value: '6 chat' },
		{ label: 'Diteruskan ke kamu', value: '2 chat' },
		{ label: 'Pesan terjadwal terkirim', value: '1' },
		{ label: 'Terjadwal berikutnya', value: 'Besok 08.00' }
	];

	readonly kpiCards: KeyValueRow[] = [
		{ label: 'Pesan masuk', value: '128', valueColor: '#141a17' },
		{ label: 'Urgent', value: '3', valueColor: '#a3261b' },
		{ label: 'Penting', value: '11', valueColor: '#141a17' },
		{ label: 'Spam', value: '4', valueColor: '#141a17' },
		{ label: 'Ancaman', value: '1', valueColor: '#a3261b' }
	];

	readonly chatTypeBars: BarMetric[] = [
		{ label: 'Obrolan biasa', count: 46, percent: 100, color: '#17694a' },
		{ label: 'Pekerjaan', count: 24, percent: 52, color: '#17694a' },
		{ label: 'Produktif', count: 19, percent: 41, color: '#17694a' },
		{ label: 'Curhat', count: 17, percent: 37, color: '#1f5fa8' },
		{ label: 'Transaksional', count: 17, percent: 37, color: '#1f5fa8' },
		{ label: 'Spam', count: 4, percent: 9, color: '#8a5200' },
		{ label: 'Ancaman', count: 1, percent: 2, color: '#a3261b' }
	];

	readonly relationBars: BarMetric[] = [
		{ label: 'Teman', count: 34, percent: 100, color: '#17694a' },
		{ label: 'Keluarga', count: 27, percent: 79, color: '#17694a' },
		{ label: 'Pasangan', count: 18, percent: 53, color: '#17694a' },
		{ label: 'Work partner', count: 16, percent: 47, color: '#17694a' },
		{ label: 'Produktif', count: 14, percent: 41, color: '#17694a' },
		{ label: 'Transaksional', count: 12, percent: 35, color: '#17694a' },
		{ label: 'Tak dikenal', count: 7, percent: 21, color: '#17694a' }
	];

	readonly transactionRows: KeyValueRow[] = [
		{ label: 'Tercatat sebagai transaksi', value: '3' },
		{ label: 'Pemasukan', value: '+ Rp350.000', valueColor: '#1f5fa8' },
		{ label: 'Pengeluaran', value: '− Rp180.000', valueColor: '#8a5200' },
		{ label: 'Menunggu pembayaran', value: 'Toko Sinar' }
	];

	readonly threatRows: KeyValueRow[] = [
		{ label: 'High', value: '1 · minta kode OTP', valueColor: '#a3261b' },
		{ label: 'Medium', value: '0' },
		{ label: 'Low', value: '0' },
		{ label: 'Balasan otomatis', value: 'Diblokir' }
	];

	setPeriod(state: RingkasanViewState, period: RingkasanPeriod) {
		state.period = period;
	}

	setSort(state: RingkasanViewState, sort: ImportantSort) {
		state.sort = sort;
	}

	getSortedCards(sort: ImportantSort): ImportantChatCard[] {
		const copy = [...this.importantCards];
		copy.sort((a, b) => {
			if (sort === 'skor') return a.orderSkor - b.orderSkor;
			if (sort === 'terbaru') return a.orderTerbaru - b.orderTerbaru;
			return a.orderUrgent - b.orderUrgent;
		});
		return copy;
	}
}
