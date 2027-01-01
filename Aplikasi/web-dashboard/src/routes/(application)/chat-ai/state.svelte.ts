import { ChatAIBlueprint, type ChatAIFormState } from './blueprint';

export class ChatAIPageState {
  blueprint = new ChatAIBlueprint();
  view = $state<ChatAIFormState>(this.blueprint.createDefaultForm());
}
