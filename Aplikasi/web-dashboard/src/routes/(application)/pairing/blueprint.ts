export type PairingPhase = 'UNPAIRED' | 'PAIRING' | 'PAIRED';

export interface PairingBarStat {
	label: string;
	count: number;
	percent: number;
}

export interface PairingViewState {
	phase: PairingPhase;
	pairingCode: string;
}

export class PairingBlueprint {
	readonly dailyStats: PairingBarStat[] = [
		{ label: 'Teman', count: 34, percent: 100 },
		{ label: 'Keluarga', count: 27, percent: 79 },
		{ label: 'Pasangan', count: 18, percent: 52 },
		{ label: 'Work partner', count: 16, percent: 47 },
		{ label: 'Produktif', count: 14, percent: 41 },
		{ label: 'Transaksional', count: 12, percent: 35 },
		{ label: 'Tak dikenal', count: 7, percent: 20 }
	];

	startPairing(state: PairingViewState) {
		state.phase = 'PAIRING';
	}

	completePairing(state: PairingViewState) {
		state.phase = 'PAIRED';
	}

	resetPairing(state: PairingViewState) {
		state.phase = 'UNPAIRED';
	}
}
