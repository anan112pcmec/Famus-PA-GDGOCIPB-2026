export type SensitivityLevel = 'Rendah' | 'Sedang' | 'Tinggi';

export interface WeightItem {
	key: string;
	value: number;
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
}

export class PengaturanBlueprint {
	readonly sensitivityLevels: SensitivityLevel[] = ['Rendah', 'Sedang', 'Tinggi'];

	createDefaults(email: string, phone: string): PengaturanFormState {
		return {
			displayName: 'Nadia Putri',
			email: email || 'nadia@email.com',
			phone: phone || '+62 812-3456-7890',
			izinFoto: false,
			izinVideo: false,
			izinDokumen: false,
			izinRekaman: false,
			catatTransaksi: false,
			sensitivity: 'Sedang',
			chatWeights: [
				{ key: 'OBROLAN_CURHAT', value: 5 },
				{ key: 'OBROLAN_BIASA', value: 3 },
				{ key: 'OBROLAN_PRODUCTIVE', value: 7 },
				{ key: 'OBROLAN_PEKERJAAN', value: 8 },
				{ key: 'OBROLAN_TRANSAKSIONAL', value: 7 },
				{ key: 'OBROLAN_ANCAMAN', value: 10 },
				{ key: 'OBROLAN_SPAM', value: 1 }
			],
			relationWeights: [
				{ key: 'FRIEND', value: 5 },
				{ key: 'FAMILY', value: 9 },
				{ key: 'PARTNER', value: 8 },
				{ key: 'WORK_PARTNER', value: 7 },
				{ key: 'PRODUCTIVE', value: 7 },
				{ key: 'TRANSACTIONAL', value: 5 },
				{ key: 'UNKNOWN', value: 2 }
			]
		};
	}

	sumWeights(items: WeightItem[]): number {
		return items.reduce((acc, item) => acc + (Number.isFinite(item.value) ? Number(item.value) : 0), 0);
	}
}
