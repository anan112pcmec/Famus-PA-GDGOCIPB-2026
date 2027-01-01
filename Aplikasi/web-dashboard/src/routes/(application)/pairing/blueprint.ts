export type PairingPhase = 'UNPAIRED' | 'PAIRING' | 'PAIRED';

export interface PairingViewState {
  phase: PairingPhase;
  pairingCode: string | null;
}
