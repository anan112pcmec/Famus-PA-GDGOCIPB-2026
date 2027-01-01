import { PromptBlueprint, type PromptFormState, type PromptTab } from './blueprint';

export class PromptPageState {
  blueprint = new PromptBlueprint();
  view = $state<PromptFormState>(this.blueprint.createDefaults());

  setTab(tab: PromptTab) {
    this.view.activeTab = tab;
  }

  markDirty() {
    this.view.dirty = true;
  }

  savePrompt() {
    this.view.dirty = false;
  }
}
