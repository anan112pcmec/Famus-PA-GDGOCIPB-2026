import { globalState } from '$lib/state/global.svelte';
import { KredensialBlueprint, type ApiKeySource, type KredensialFormState } from './blueprint';

export class KredensialPageState {
	blueprint = new KredensialBlueprint();
	form = $state<KredensialFormState>({
		currentPassword: '',
		newPassword: '',
		confirmPassword: '',
		apiKeySource: 'custom',
		maskedKey: 'AIza••••••••••••9k2f',
		newApiKey: '',
		updatedLabel: 'diperbarui 10 Des'
	});

	setApiKeySource(source: ApiKeySource) {
		this.form.apiKeySource = source;
	}

	changePassword() {
		const err = this.blueprint.validatePasswordChange(this.form);
		if (err) {
			globalState.showToast(err);
			return;
		}
		this.form.currentPassword = '';
		this.form.newPassword = '';
		this.form.confirmPassword = '';
		globalState.showToast('Password berhasil diubah');
	}

	saveApiKey() {
		const raw = this.form.newApiKey.trim();
		if (!raw) {
			globalState.showToast('Tempel API key baru terlebih dahulu');
			return;
		}
		this.form.maskedKey = this.blueprint.maskKey(raw);
		this.form.newApiKey = '';
		this.form.updatedLabel = 'baru saja diperbarui';
		globalState.showToast('API key disimpan terenkripsi');
	}

	deleteApiKey() {
		this.form.maskedKey = null;
		this.form.updatedLabel = 'belum ada key';
		globalState.showToast('API key dihapus');
	}
}
