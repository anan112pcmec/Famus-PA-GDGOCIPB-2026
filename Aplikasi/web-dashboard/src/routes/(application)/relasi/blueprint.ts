export type RelasiCategory = 'Kontak' | 'Grup' | 'Komunitas';
export type RelasiSort = 'aktif' | 'tidak_aktif';
export type RelationLabel =
	| 'FRIEND'
	| 'FAMILY'
	| 'PARTNER'
	| 'WORK_PARTNER'
	| 'PRODUCTIVE'
	| 'TRANSACTIONAL'
	| 'UNKNOWN';

export interface RelasiEntry {
	id: string;
	name: string;
	category: RelasiCategory;
	messageCount: number;
	label: RelationLabel;
	monitored: boolean;
}

export interface RelasiViewState {
	activeCategory: RelasiCategory;
	searchQuery: string;
	sort: RelasiSort;
}

export class RelasiBlueprint {
	readonly categories: RelasiCategory[] = ['Kontak', 'Grup', 'Komunitas'];
	readonly labels: RelationLabel[] = [
		'FRIEND',
		'FAMILY',
		'PARTNER',
		'WORK_PARTNER',
		'PRODUCTIVE',
		'TRANSACTIONAL',
		'UNKNOWN'
	];

	readonly initialEntries: RelasiEntry[] = [
		{ id: 'rel-1', name: 'Raka', category: 'Kontak', messageCount: 214, label: 'PRODUCTIVE', monitored: true },
		{ id: 'rel-2', name: 'Ibu', category: 'Kontak', messageCount: 96, label: 'FAMILY', monitored: true },
		{ id: 'rel-3', name: 'Toko Sinar', category: 'Kontak', messageCount: 12, label: 'TRANSACTIONAL', monitored: true },
		{ id: 'rel-4', name: '+62 8xx-1122', category: 'Kontak', messageCount: 2, label: 'UNKNOWN', monitored: false },
		{ id: 'rel-5', name: 'Proyek KP', category: 'Grup', messageCount: 148, label: 'PRODUCTIVE', monitored: true },
		{ id: 'rel-6', name: 'Keluarga Inti', category: 'Grup', messageCount: 74, label: 'FAMILY', monitored: true },
		{ id: 'rel-7', name: 'Info Loker Kantor', category: 'Grup', messageCount: 18, label: 'PRODUCTIVE', monitored: false },
		{ id: 'rel-8', name: 'Alumni 2025', category: 'Komunitas', messageCount: 65, label: 'FRIEND', monitored: true }
	];

	getVisibleEntries(entries: RelasiEntry[], state: RelasiViewState): RelasiEntry[] {
		const q = state.searchQuery.trim().toLowerCase();
		const filtered = entries.filter((entry) => {
			if (entry.category !== state.activeCategory) return false;
			if (q && !entry.name.toLowerCase().includes(q)) return false;
			return true;
		});
		return filtered.sort((a, b) =>
			state.sort === 'aktif' ? b.messageCount - a.messageCount : a.messageCount - b.messageCount
		);
	}

	toggleMonitored(entry: RelasiEntry) {
		entry.monitored = !entry.monitored;
	}

	setLabel(entry: RelasiEntry, nextLabel: RelationLabel) {
		entry.label = nextLabel;
	}
}
