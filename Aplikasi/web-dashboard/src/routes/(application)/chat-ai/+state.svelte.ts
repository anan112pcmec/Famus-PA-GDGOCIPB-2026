import { globalState } from '$lib/state/global.svelte';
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
		globalState.showToast('Percakapan dibersihkan');
	}

	approveDraft() {
		this.view.draftStatus = 'approved';
		globalState.showToast('Draf disetujui & dikirim');
	}

	editDraft() {
		this.view.input = 'Siap bro, revisinya kukirim sebelum jam 3 ya.';
		globalState.showToast('Draf dimuat ke kotak pesan');
	}

	discardDraft() {
		this.view.draftStatus = 'discarded';
		globalState.showToast('Draf dibuang');
	}

	sendPrompt(preset?: string) {
		const text = (preset ?? this.view.input).trim();
		if (!text) return;
		this.extraTurns.push(this.blueprint.buildReply(text));
		if (!preset) this.view.input = '';
	}

	saveAssistant() {
		this.view.mode = 'chat';
		globalState.showToast('Pengaturan asisten AI disimpan');
	}
}
