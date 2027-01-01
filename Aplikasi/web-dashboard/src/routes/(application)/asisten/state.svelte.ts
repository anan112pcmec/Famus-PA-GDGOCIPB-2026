import { AsistenBlueprint, type AsistenViewState } from './blueprint';

export class AsistenPageState {
	blueprint = new AsistenBlueprint();
	view = $state<AsistenViewState>(this.blueprint.createDefaults());
}
