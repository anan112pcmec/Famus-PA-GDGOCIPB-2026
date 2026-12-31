import { BotWhatsappState, UsersDataState } from '#lib/state/global.svelte.ts';
import { PairingBlueprint, type PairingViewState } from './blueprint';

export class PairingPageState {
	blueprint = new PairingBlueprint();
	view = $state<PairingViewState>({
		phase: BotWhatsappState.isPaired() || UsersDataState.bs?.status === 'PAIRED' ? 'PAIRED' : 'UNPAIRED',
		pairingCode: 'K7QD-92MF'
	});
	private pairTimer: ReturnType<typeof setTimeout> | null = null;

	get dailyStats() {
		return this.blueprint.dailyStats;
	}

	togglePower() {
		if (this.view.phase === 'UNPAIRED') {
			this.blueprint.startPairing(this.view);
			if (this.pairTimer) clearTimeout(this.pairTimer);
			this.pairTimer = setTimeout(() => {
				this.blueprint.completePairing(this.view);
				this.pairTimer = null;
			}, 8000);
		} else {
			if (this.pairTimer) {
				clearTimeout(this.pairTimer);
				this.pairTimer = null;
			}
			this.blueprint.resetPairing(this.view);
		}
	}

	destroy() {
		if (this.pairTimer) {
			clearTimeout(this.pairTimer);
			this.pairTimer = null;
		}
	}
}
