import {
	ChatBlueprint,
	type ChatFilterTab,
	type ChatViewState
} from './blueprint';

export class ChatPageState {
	blueprint = new ChatBlueprint();
	view = $state<ChatViewState>({
		activeTab: 'Semua',
		searchQuery: '',
		selectedRoomId: '',
		showScheduled: false,
		showFilterBar: false,
		relationFilter: 'SEMUA',
		chatTypeFilter: 'SEMUA',
		urgencyFilter: 'SEMUA',
		scheduledForm: {
			target: '',
			scheduleLabel: '',
			message: ''
		}
	});

	applyRoomFromQuery(roomId: string | null) {
		if (roomId) this.blueprint.selectRoom(this.view, roomId);
	}

	setTab(tab: ChatFilterTab) {
		this.view.activeTab = tab;
	}

	selectRoom(roomId: string) {
		this.blueprint.selectRoom(this.view, roomId);
	}

	openScheduled() {
		this.view.showScheduled = true;
	}

	toggleFilterBar() {
		this.view.showFilterBar = !this.view.showFilterBar;
	}

}
