export type PairingStatus = 'Paired' | 'Unpaired';

export interface UserCredential {
  id: string;
  email: string;
  nomor_telephone: string;
}

class GlobalAppState {
  pairingStatus = $state<PairingStatus>('Unpaired');
  credential = $state<UserCredential>({
    id: 'usr-murot-01',
    email: 'pengguna@Murot-SCA.local',
    nomor_telephone: '+6281234567890',
  });
  toastMessage = $state<string | null>(null);
  private toastTimer: ReturnType<typeof setTimeout> | null = null;

  setPaired() {
    this.pairingStatus = 'Paired';
  }

  setUnpaired() {
    this.pairingStatus = 'Unpaired';
  }

  updateCredential(next: Partial<UserCredential>) {
    this.credential = {
      ...this.credential,
      ...next,
    };
  }

  showToast(message: string, durationMs = 1800) {
    this.toastMessage = message;
    if (this.toastTimer) {
      clearTimeout(this.toastTimer);
    }
    this.toastTimer = setTimeout(() => {
      this.toastMessage = null;
      this.toastTimer = null;
    }, durationMs);
  }

  clearToast() {
    if (this.toastTimer) {
      clearTimeout(this.toastTimer);
      this.toastTimer = null;
    }
    this.toastMessage = null;
  }
}

export const globalState = new GlobalAppState();
