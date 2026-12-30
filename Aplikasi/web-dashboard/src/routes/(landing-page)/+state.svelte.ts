import { LandingBlueprint, type LandingFeature, type LandingViewState } from './blueprint';

export class LandingPageState {
	blueprint = new LandingBlueprint();
	view = $state<LandingViewState>({
		activeFeatureIndex: null
	});

	readonly features: LandingFeature[] = [
		{
			title: 'Ringkasan & prioritas',
			description: 'Info penting dari personal, grup, komunitas.'
		},
		{
			title: 'Peringatan risiko',
			description: 'Spam, penipuan, dan ancaman ditandai.'
		},
		{
			title: 'Kendali di tanganmu',
			description: 'Atur apa yang boleh diproses, putuskan kapan saja.'
		}
	];

	selectFeature(index: number) {
		this.blueprint.selectFeature(this.view, index);
	}

	resetSelection() {
		this.blueprint.resetSelection(this.view);
	}
}
