export type PromptTab = 'threat' | 'chat_type' | 'transaction';

export interface CustomChatTypeItem {
	id: string;
	label: string;
	note: string;
	text: string;
}

export interface TestResult {
	badge: string;
	color: string;
	summary: string;
	action: string;
}

export interface PromptFormState {
	activeTab: PromptTab;
	dirty: boolean;
	threatLow: string;
	threatMedium: string;
	threatHigh: string;
	threatException: string;
	threatSample: string;
	typeSpam: string;
	typeCurhat: string;
	typePekerjaan: string;
	typeSample: string;
	customTypes: CustomChatTypeItem[];
	txIncluded: string;
	txExcluded: string;
	txSample: string;
	txFields: {
		nominal: boolean;
		arah: boolean;
		pihak: boolean;
		keperluan: boolean;
		tanggal: boolean;
		lunas: boolean;
	};
}

export class PromptBlueprint {
	createDefaults(): PromptFormState {
		return {
			activeTab: 'threat',
			dirty: false,
			threatLow:
				'Buatku, ancaman rendah itu gangguan yang tidak meminta apa-apa dariku: promosi yang tidak kuminta, broadcast, atau tautan acak dari nomor tak dikenal. Cukup ditandai di ringkasan, tidak perlu notifikasi.',
			threatMedium:
				'Ancaman sedang kalau pengirim mulai menekan atau memancing: hadiah/undian dari nomor asing, orang mengaku kenalan yang ganti nomor, tagihan tanpa nominal jelas, ajakan investasi cepat untung. Beri peringatan dan jangan pernah balas otomatis.',
			threatHigh:
				'Ancaman tinggi kalau ada bahaya nyata: diminta kode OTP/PIN, diminta transfer, file APK atau tautan login palsu, pemerasan, ancaman kekerasan, atau data pribadiku disebarkan. Beri notifikasi segera, blokir semua balasan otomatis, dan sarankan aku melapor.',
			threatException:
				'Kontak dan grup berikut tidak pernah dianggap ancaman walau pesannya terlihat mirip: keluarga inti, Raka (rekan kerja), dan grup Proyek KP. Mereka memang sering mengirim tautan dan meminta transfer patungan.',
			threatSample: 'Selamat! Kamu menang undian 50 juta, klik link ini untuk klaim hadiah',
			typeSpam:
				'Spam buatku: promo toko yang tidak kuikuti, broadcast berantai, undangan grup judi/pinjol/trading, tawaran kerja tanpa detail, dan pesan massal dari nomor asing. Grup jual-beli komplek yang kuikuti sendiri BUKAN spam.',
			typeCurhat:
				'Curhat itu cerita perasaan dari orang dekat, biasanya panjang dan sering malam hari, dengan kata seperti capek, sedih, bingung, kepikiran. Jangan diringkas dingin. Tandai penting dan sarankan aku membalas dengan empati. Keluhan soal kerjaan dari rekan tetap curhat kalau intinya perasaan.',
			typePekerjaan:
				'Pekerjaan itu pesan dari atasan, rekan, atau klien yang berisi tugas, deadline, revisi, rapat, atau dokumen. Grup Proyek KP dan Kantor selalu dianggap pekerjaan. Naikkan urgensi kalau ada tenggat dalam 24 jam.',
			typeSample: 'Bro, capek banget hari ini, kepikiran terus soal kemarin',
			customTypes: [],
			txIncluded:
				'Yang kuanggap transaksi: transfer bank atau e-wallet, tagihan dan cicilan, patungan atau urunan, bayar belanja atau COD, serta utang-piutang antar teman, selama ada nominal dan kesepakatan jelas.',
			txExcluded:
				"Yang BUKAN transaksi: tanya harga tanpa kesepakatan, promo atau diskon, angka yang bukan uang (jam, tanggal, nomor rumah), dan kabar ‘nanti kita bayar’ tanpa nominal.",
			txSample: 'Patungan makan tadi, bagianku 180rb ya, transfer ke Raka',
			txFields: {
				nominal: true,
				arah: true,
				pihak: true,
				keperluan: true,
				tanggal: true,
				lunas: false
			}
		};
	}

	evaluateThreat(sample: string): TestResult {
		const s = sample.toLowerCase();
		if (s.includes('otp') || s.includes('pin') || s.includes('apk') || s.includes('sebar')) {
			return {
				badge: '■ HIGH',
				color: '#a3261b',
				summary: 'Indikasi bahaya nyata (OTP/PIN/APK/ancaman).',
				action: 'Aksi: notifikasi segera, blokir semua balasan otomatis.'
			};
		}
		if (s.includes('undian') || s.includes('hadiah') || s.includes('investasi')) {
			return {
				badge: '■ MEDIUM',
				color: '#8a5200',
				summary: 'Hadiah dari nomor tak dikenal.',
				action: 'Aksi: beri peringatan, jangan balas otomatis.'
			};
		}
		return {
			badge: '■ LOW',
			color: '#17694a',
			summary: 'Gangguan ringan tanpa permintaan sensitif.',
			action: 'Aksi: tandai saja di ringkasan.'
		};
	}

	evaluateChatType(sample: string): TestResult {
		const s = sample.toLowerCase();
		if (s.includes('promo') || s.includes('diskon') || s.includes('pinjol')) {
			return {
				badge: '■ SPAM',
				color: '#a3261b',
				summary: 'Pesan promosi massal / spam.',
				action: 'Aksi: sembunyikan dari prioritas.'
			};
		}
		if (s.includes('revisi') || s.includes('deadline') || s.includes('rapat')) {
			return {
				badge: '■ PEKERJAAN',
				color: '#17694a',
				summary: 'Berkaitan dengan tugas atau pekerjaan.',
				action: 'Aksi: urutkan sesuai tenggat waktu.'
			};
		}
		return {
			badge: '■ CURHAT',
			color: '#1f5fa8',
			summary: 'Cerita perasaan dari orang dekat.',
			action: 'Aksi: tandai penting, sarankan balasan empati.'
		};
	}

	evaluateTransaction(sample: string): TestResult {
		const s = sample.toLowerCase();
		if (!/\d/.test(s) || s.includes('nanti')) {
			return {
				badge: 'BUKAN TRANSAKSI',
				color: '#56615b',
				summary: 'Tidak ada nominal atau kesepakatan yang jelas.',
				action: 'Aksi: diabaikan dari catatan Keuangan.'
			};
		}
		return {
			badge: '− Rp180.000 · TRANSAKSI',
			color: '#8a5200',
			summary: 'Patungan makan, pihak: Raka.',
			action: 'Aksi: catat ke Keuangan, status belum lunas.'
		};
	}
}
