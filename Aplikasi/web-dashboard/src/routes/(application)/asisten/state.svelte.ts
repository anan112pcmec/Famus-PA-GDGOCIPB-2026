import { AsistenBlueprint, type AsistenViewState, type QuickMessage } from './blueprint';

export class AsistenPageState {
	blueprint = new AsistenBlueprint();
	messages = $state<QuickMessage[]>(this.blueprint.initialMessages.map((m) => ({ ...m })));
	view = $state<AsistenViewState>({
		questionInput: '',
		autoReplyIdle: false,
		replyWhenOnline: false,
		personaText: '',
		boundariesText: '',
		draftStatus: 'pending'
	});

	approveDraft() {
		this.view.draftStatus = 'approved';
	}

	editDraft() {
		this.view.questionInput = 'Siap, aku selesaikan Kamis.';
		this.view.draftStatus = 'editing';
	}

	sendQuestion() {
		const text = this.view.questionInput.trim();
		if (!text) return;
		this.messages.push(...this.blueprint.createUserReply(text));
		this.view.questionInput = '';
	}

	savePrompt() {
	}
}
