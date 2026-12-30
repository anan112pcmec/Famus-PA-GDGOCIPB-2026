export type ApiKeySource = 'custom' | 'system';

export interface KredensialFormState {
	currentPassword: string;
	newPassword: string;
	confirmPassword: string;
	apiKeySource: ApiKeySource;
	maskedKey: string | null;
	newApiKey: string;
	updatedLabel: string;
}

export class KredensialBlueprint {
	maskKey(raw: string): string {
		const trimmed = raw.trim();
		if (trimmed.length <= 8) return '••••••••';
		return `${trimmed.slice(0, 4)}••••••••••••${trimmed.slice(-4)}`;
	}

	validatePasswordChange(state: KredensialFormState): string | null {
		if (!state.currentPassword) return 'Masukkan password saat ini';
		if (state.newPassword.length < 8) return 'Password baru minimal 8 karakter';
		if (state.newPassword !== state.confirmPassword) return 'Konfirmasi password tidak cocok';
		return null;
	}
}
