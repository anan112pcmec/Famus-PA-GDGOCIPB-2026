import { ChatAIBlueprint, type ChatAIFormState, type CustomUserTurn } from './blueprint';

export class ChatAIPageState {
	blueprint = new ChatAIBlueprint();
	view = $state<ChatAIFormState>(this.blueprint.createDefaultForm());
	extraTurns = $state<CustomUserTurn[]>([]);

	openEdit() {
		this.view.mode = 'edit';
	}

	openChat() {
		this.view.mode = 'chat';
	}

	clearConversation() {
		this.view.cleared = true;
		this.extraTurns = [];
	}

	approveDraft() {
		this.view.draftStatus = 'approved';
	}

	editDraft() {
		this.view.input = 'Siap bro, revisinya kukirim sebelum jam 3 ya.';
	}

	discardDraft() {
		this.view.draftStatus = 'discarded';
	}

	sendPrompt(preset?: string) {
		const text = (preset ?? this.view.input).trim();
		if (!text) return;
		this.extraTurns.push(this.blueprint.buildReply(text));
		if (!preset) this.view.input = '';
	}

	saveAssistant() {
		this.view.mode = 'chat';
	}
}
