export interface DaftarFormState {
	nama: string;
	email: string;
	nomorWhatsApp: string;
	kataSandi: string;
}

export class DaftarBlueprint {
	setField<K extends keyof DaftarFormState>(state: DaftarFormState, key: K, value: string) {
		state[key] = value;
	}

	resetForm(state: DaftarFormState) {
		state.nama = '';
		state.email = '';
		state.nomorWhatsApp = '';
		state.kataSandi = '';
	}
}
