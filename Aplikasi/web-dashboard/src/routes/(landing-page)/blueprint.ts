export interface LandingFeature {
	title: string;
	description: string;
}

export interface LandingViewState {
	activeFeatureIndex: number | null;
}

export class LandingBlueprint {
	selectFeature(state: LandingViewState, index: number) {
		state.activeFeatureIndex = state.activeFeatureIndex === index ? null : index;
	}

	resetSelection(state: LandingViewState) {
		state.activeFeatureIndex = null;
	}
}
