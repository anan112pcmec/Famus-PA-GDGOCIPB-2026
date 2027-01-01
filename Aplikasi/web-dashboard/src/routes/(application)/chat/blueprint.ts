export type ChatFilterTab = 'Semua' | 'Personal' | 'Grup' | 'Komunitas';

export interface ScheduledFormState {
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

	selectRoom(state: ChatViewState, roomId: string) {
		state.selectedRoomId = roomId;
		state.showScheduled = false;
	}
}
