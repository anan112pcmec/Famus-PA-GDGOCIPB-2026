import { globalState } from '$lib/state/global.svelte';
import { PairingBlueprint, type PairingViewState } from './blueprint';

export class PairingPageState {
	blueprint = new PairingBlueprint();
	view = $state<PairingViewState>({
		phase: globalState.pairingStatus === 'Paired' ? 'PAIRED' : 'UNPAIRED',
		pairingCode: 'K7QD-92MF'
	});
	private pairTimer: ReturnType<typeof setTimeout> | null = null;

	get dailyStats() {
		return this.blueprint.dailyStats;
	}

	togglePower() {
		if (this.view.phase === 'UNPAIRED') {
			this.blueprint.startPairing(this.view);
			globalState.showToast('Masukkan kode pairing di WhatsApp');
			if (this.pairTimer) clearTimeout(this.pairTimer);
			this.pairTimer = setTimeout(() => {
				this.blueprint.completePairing(this.view);
				globalState.setPaired();
				globalState.showToast('WhatsApp berhasil terhubung');
				this.pairTimer = null;
			}, 8000);
		} else {
			if (this.pairTimer) {
				clearTimeout(this.pairTimer);
				this.pairTimer = null;
			}
			this.blueprint.resetPairing(this.view);
			globalState.setUnpaired();
			globalState.showToast('Pairing diputuskan');
		}
	}

	destroy() {
		if (this.pairTimer) {
			clearTimeout(this.pairTimer);
			this.pairTimer = null;
		}
	}
}
