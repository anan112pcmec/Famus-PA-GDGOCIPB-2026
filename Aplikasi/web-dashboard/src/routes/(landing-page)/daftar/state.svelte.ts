import { goto } from '$app/navigation';
import { UsersDataState } from '#lib/state/global.svelte.ts';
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

		await UsersDataState.AuthRegis(
			nextEmail,
			this.form.kataSandi,
			this.form.nama.trim() || undefined,
			nextPhone || undefined
		);
		await goto('/masuk');
	}
}
