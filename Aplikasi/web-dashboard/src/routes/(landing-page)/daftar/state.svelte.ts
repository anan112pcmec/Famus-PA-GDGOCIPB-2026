import { goto } from '$app/navigation';
import { globalState } from '#lib/state/global.svelte';
import { DaftarBlueprint, type DaftarFormState } from './blueprint';

export class DaftarPageState {
	blueprint = new DaftarBlueprint();
	form = $state<DaftarFormState>({
		nama: '',
		email: '',
		nomorWhatsApp: '',
		kataSandi: ''
	});

	setField<K extends keyof DaftarFormState>(key: K, value: string) {
		this.blueprint.setField(this.form, key, value);
	}

	async submitDaftar(event: MouseEvent) {
		event.preventDefault();
		const nextEmail = this.form.email.trim();
		const nextPhone = this.form.nomorWhatsApp.trim();

		if (nextEmail || nextPhone) {
			globalState.updateCredential({
				email: nextEmail || globalState.credential.email,
				nomor_telephone: nextPhone || globalState.credential.nomor_telephone
			});
		}

		globalState.showToast('Akun terdaftar (prototipe)');
		await goto('/masuk');
	}
}
