import { globalState } from '$lib/state/global.svelte';
import {
	ChatBlueprint,
	type ChatFilterTab,
	type ChatViewState,
	type ScheduledChatItem,
	type ScheduledFormState
} from './blueprint';

export class ChatPageState {
	blueprint = new ChatBlueprint();
	view = $state<ChatViewState>({
		activeTab: 'Semua',
		searchQuery: '',
		selectedRoomId: 'k1',
		showScheduled: false,
		showFilterBar: false,
		relationFilter: 'SEMUA',
		chatTypeFilter: 'SEMUA',
		urgencyFilter: 'SEMUA',
		scheduledForm: {
			category: 'Kontak',
			target: '',
			scheduleLabel: '',
			message: ''
		}
	});
	scheduled = $state<ScheduledChatItem[]>(this.blueprint.initialScheduled.map((i) => ({ ...i })));

	get visibleRooms() {
		return this.blueprint.getFilteredRooms(this.view);
	}

	get activeRoom() {
		return this.blueprint.getRoomById(this.view.selectedRoomId);
	}

	applyRoomFromQuery(roomId: string | null) {
		if (roomId) {
			this.blueprint.selectRoom(this.view, roomId);
		}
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

	setScheduledCategory(category: ScheduledFormState['category']) {
		this.view.scheduledForm.category = category;
	}

	editScheduled(item: ScheduledChatItem) {
		this.view.scheduledForm.target = item.target;
		this.view.scheduledForm.scheduleLabel = item.scheduleLabel;
		this.view.scheduledForm.message = item.message;
		globalState.showToast(`Memuat draf jadwal untuk ${item.target}`);
	}

	cancelScheduled(id: string) {
		this.scheduled = this.scheduled.filter((item) => item.id !== id);
		globalState.showToast('Pesan terjadwal dibatalkan');
	}

	resendScheduled(item: ScheduledChatItem) {
		item.status = 'MENUNGGU';
		globalState.showToast(`Dijadwalkan ulang ke ${item.target}`);
	}

	deleteScheduled(id: string) {
		this.scheduled = this.scheduled.filter((item) => item.id !== id);
		globalState.showToast('Pesan terjadwal dihapus');
	}

	submitScheduled() {
		const added = this.blueprint.addScheduledItem(this.scheduled, this.view.scheduledForm);
		if (!added) {
			globalState.showToast('Isi tujuan dan pesan terlebih dahulu');
			return;
		}
		globalState.showToast(`Pesan ke ${added.target} dijadwalkan`);
	}
}
