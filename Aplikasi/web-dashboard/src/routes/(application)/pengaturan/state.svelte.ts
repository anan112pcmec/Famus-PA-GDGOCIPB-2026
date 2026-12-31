import { PengaturanBlueprint, type PengaturanFormState, type SensitivityLevel } from './blueprint';

export class PengaturanPageState {
	blueprint = new PengaturanBlueprint();
	form = $state<PengaturanFormState>(
		this.blueprint.createDefaults('', '')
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

}
