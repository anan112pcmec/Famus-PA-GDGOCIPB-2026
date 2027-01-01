import { BotWhatsappState, UsersDataState } from '#lib/state/global.svelte.ts';
import type { PairingViewState } from './blueprint';

export class PairingPageState {
  view = $state<PairingViewState>({
    phase:
      BotWhatsappState.isPaired() || UsersDataState.bs?.status === 'PAIRED' ? 'PAIRED' : 'UNPAIRED',
    pairingCode: BotWhatsappState.pairing_code,
  });
}
