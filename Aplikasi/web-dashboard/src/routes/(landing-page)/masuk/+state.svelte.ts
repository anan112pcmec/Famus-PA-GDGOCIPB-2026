import { goto } from '$app/navigation';
import { globalState } from '$lib/state/global.svelte';
import { MasukBlueprint, type MasukFormState } from './blueprint';

export class MasukPageState {
	blueprint = new MasukBlueprint();
	form = $state<MasukFormState>({
		email: '',
		kataSandi: ''
	});

	setField<K extends keyof MasukFormState>(key: K, value: string) {
		this.blueprint.setField(this.form, key, value);
	}

	async submitMasuk(event: MouseEvent) {
		event.preventDefault();
		const nextEmail = this.form.email.trim();
		if (nextEmail) {
			globalState.updateCredential({ email: nextEmail });
		}
		await goto('/pairing');
	}
}
