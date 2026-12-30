import { goto } from '$app/navigation';
import { globalState } from '#lib/state/global.svelte';
import { PengaturanBlueprint, type PengaturanFormState, type SensitivityLevel } from './blueprint';

export class PengaturanPageState {
	blueprint = new PengaturanBlueprint();
	form = $state<PengaturanFormState>(
		this.blueprint.createDefaults(
			globalState.credential.email,
			globalState.credential.nomor_telephone
		)
	);

	get chatTotal() {
		return this.blueprint.sumWeights(this.form.chatWeights);
	}

	get relationTotal() {
		return this.blueprint.sumWeights(this.form.relationWeights);
	}

	setSensitivity(level: SensitivityLevel) {
		this.form.sensitivity = level;
	}

	saveProfile() {
		globalState.updateCredential({
			email: this.form.email.trim() || globalState.credential.email,
			nomor_telephone: this.form.phone.trim() || globalState.credential.nomor_telephone
		});
		globalState.showToast('Profil tersimpan');
	}

	saveSettings() {
		globalState.showToast('Pengaturan tersimpan');
	}

	disconnectPairing() {
		globalState.setUnpaired();
		globalState.showToast('Pairing WhatsApp diputuskan');
	}

	async repairWhatsapp() {
		await goto('/pairing');
	}

	async logoutAccount() {
		globalState.setUnpaired();
		globalState.showToast('Keluar akun');
		await goto('/');
	}
}
