import { CHAT_ROOMS, type ChatCategory, type ChatRoom } from './chat-data';

export type ChatFilterTab = 'Semua' | ChatCategory;
export type ScheduledStatus = 'MENUNGGU' | 'GAGAL' | 'TERKIRIM';

export interface ScheduledChatItem {
	id: string;
	target: string;
	status: ScheduledStatus;
	scheduleLabel: string;
	message: string;
}

export interface ScheduledFormState {
	category: 'Kontak' | 'Grup' | 'Komunitas';
	target: string;
	scheduleLabel: string;
	message: string;
}

export interface ChatViewState {
	activeTab: ChatFilterTab;
	searchQuery: string;
	selectedRoomId: string;
	showScheduled: boolean;
	showFilterBar: boolean;
	relationFilter: string;
	chatTypeFilter: string;
	urgencyFilter: string;
	scheduledForm: ScheduledFormState;
}

export class ChatBlueprint {
	readonly tabs: ChatFilterTab[] = ['Semua', 'Personal', 'Grup', 'Komunitas'];
	readonly scheduledCategories: ScheduledFormState['category'][] = ['Kontak', 'Grup', 'Komunitas'];
	readonly scoreLegend = [
		{ score: 1, bg: '#f3f4f6', color: '#14532d' },
		{ score: 2, bg: '#e7f8ed', color: '#14532d' },
		{ score: 3, bg: '#d5f2df', color: '#14532d' },
		{ score: 4, bg: '#bfebcf', color: '#14532d' },
		{ score: 5, bg: '#a3e2ba', color: '#14532d' },
		{ score: 6, bg: '#7fd6a0', color: '#14532d' },
		{ score: 7, bg: '#15803d', color: '#fff' },
		{ score: 8, bg: '#137437', color: '#fff' },
		{ score: 9, bg: '#116831', color: '#fff' },
		{ score: 10, bg: '#0e5c2b', color: '#fff' }
	];

	readonly initialScheduled: ScheduledChatItem[] = [
		{
			id: 'sch-1',
			target: 'Grup Proyek KP',
			status: 'MENUNGGU',
			scheduleLabel: 'Besok 08.00',
			message: 'Pengingat: revisi dikumpul Jumat.'
		},
		{
			id: 'sch-2',
			target: 'Ibu',
			status: 'MENUNGGU',
			scheduleLabel: 'Sabtu 07.00',
			message: 'Jangan lupa Minggu kumpul di rumah ya.'
		},
		{
			id: 'sch-3',
			target: 'Raka',
			status: 'GAGAL',
			scheduleLabel: 'Kemarin 15.00',
			message: 'Revisinya sudah kukirim ya.'
		},
		{
			id: 'sch-4',
			target: 'Alumni 2025',
			status: 'TERKIRIM',
			scheduleLabel: '12 Des 19.00',
			message: 'Terima kasih sudah datang, sampai jumpa!'
		}
	];

	getFilteredRooms(state: ChatViewState): ChatRoom[] {
		const q = state.searchQuery.trim().toLowerCase();
		const hasExtraFilter =
			Boolean(q) ||
			state.activeTab !== 'Semua' ||
			state.relationFilter !== 'SEMUA' ||
			state.chatTypeFilter !== 'SEMUA' ||
			state.urgencyFilter !== 'SEMUA';

		return CHAT_ROOMS.filter((room) => {
			if (!room.listMeta && !hasExtraFilter) return false;
			if (!room.listMeta) return false;
			if (state.activeTab !== 'Semua' && room.category !== state.activeTab) return false;
			if (state.relationFilter !== 'SEMUA' && !room.subtitle.includes(state.relationFilter)) {
				return false;
			}
			if (state.chatTypeFilter !== 'SEMUA' && !room.subtitle.includes(state.chatTypeFilter)) {
				return false;
			}
			if (
				state.urgencyFilter === 'URGENT' &&
				!room.listMeta.meta.includes('URGENT')
			) {
				return false;
			}
			if (q) {
				const haystack = `${room.name} ${room.subtitle} ${room.listMeta.preview}`.toLowerCase();
				if (!haystack.includes(q)) return false;
			}
			return true;
		});
	}

	getRoomById(id: string): ChatRoom {
		return CHAT_ROOMS.find((room) => room.id === id) ?? CHAT_ROOMS[0];
	}

	selectRoom(state: ChatViewState, roomId: string) {
		if (CHAT_ROOMS.some((r) => r.id === roomId)) {
			state.selectedRoomId = roomId;
			state.showScheduled = false;
		}
	}

	toggleScheduled(state: ChatViewState) {
		state.showScheduled = !state.showScheduled;
	}

	statusColor(status: ScheduledStatus): string {
		if (status === 'TERKIRIM') return '#17694a';
		if (status === 'GAGAL') return '#a3261b';
		return '#8a5200';
	}

	addScheduledItem(items: ScheduledChatItem[], form: ScheduledFormState): ScheduledChatItem | null {
		const target = form.target.trim();
		const scheduleLabel = form.scheduleLabel.trim();
		const message = form.message.trim();
		if (!target || !message) return null;
		const item: ScheduledChatItem = {
			id: `sch-${Date.now()}`,
			target,
			status: 'MENUNGGU',
			scheduleLabel: scheduleLabel || 'Besok 09.00',
			message
		};
		items.unshift(item);
		form.target = '';
		form.scheduleLabel = '';
		form.message = '';
		return item;
	}
}
