export interface QuickMessage {
	id: string;
	role: 'user' | 'assistant' | 'draft';
	text: string;
}

export interface AsistenViewState {
	questionInput: string;
	autoReplyIdle: boolean;
	replyWhenOnline: boolean;
	personaText: string;
	boundariesText: string;
	draftStatus: 'pending' | 'approved' | 'editing';
}

export class AsistenBlueprint {
	readonly initialMessages: QuickMessage[] = [
		{ id: 'm1', role: 'user', text: 'Ada yang penting dari grup proyek?' },
		{ id: 'm2', role: 'assistant', text: 'Ada: revisi dikumpul Jumat. Mau aku buatkan balasan?' },
		{ id: 'm3', role: 'draft', text: 'Draf: “Siap, aku selesaikan Kamis.”' }
	];

	createUserReply(question: string): QuickMessage[] {
		const id = Date.now();
		return [
			{ id: `u-${id}`, role: 'user', text: question },
			{
				id: `a-${id}`,
				role: 'assistant',
				text: 'Oke, ini prototipe lokal. Saat terhubung backend, aku akan memeriksa konteks chat yang diizinkan.'
			}
		];
	}
}
