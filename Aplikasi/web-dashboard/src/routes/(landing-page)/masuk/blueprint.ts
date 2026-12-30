export interface MasukFormState {
	email: string;
	kataSandi: string;
}

export class MasukBlueprint {
	setField<K extends keyof MasukFormState>(state: MasukFormState, key: K, value: string) {
		state[key] = value;
	}

	resetForm(state: MasukFormState) {
		state.email = '';
		state.kataSandi = '';
	}
}
