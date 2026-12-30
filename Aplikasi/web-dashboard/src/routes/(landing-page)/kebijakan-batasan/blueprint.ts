export interface KebijakanControlCard {
  title: string;
  description: string;
}

export interface KebijakanLegalRef {
  label: string;
  detail: string;
}

export interface KebijakanPasal {
  number: string;
  title: string;
  points: string[];
  legalRefs: KebijakanLegalRef[];
}

export interface KebijakanViewState {
  agreed: boolean;
}

export class KebijakanBlueprint {
  setAgreed(state: KebijakanViewState, value: boolean) {
    state.agreed = value;
  }

  toggleAgreed(state: KebijakanViewState) {
    state.agreed = !state.agreed;
  }

  canProceed(state: KebijakanViewState): boolean {
    return state.agreed;
  }
}
