export type PromptTab = 'threat' | 'chat_type' | 'transaction';

export interface PromptFormState {
  activeTab: PromptTab;
  dirty: boolean;
}

export class PromptBlueprint {
  createDefaults(): PromptFormState {
    return { activeTab: 'threat', dirty: false };
  }
}
