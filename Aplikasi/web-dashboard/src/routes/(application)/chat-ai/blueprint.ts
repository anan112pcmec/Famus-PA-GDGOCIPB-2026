export type ChatAIMode = 'chat' | 'edit';
export type ThreatSensitivity = 'Rendah' | 'Sedang' | 'Tinggi';
export type AssistantChatMode = 'Tanya jawab' | 'Proaktif';

export interface CustomUserTurn {
	id: string;
	question: string;
	time: string;
	answer: string;
}

export interface ChatAIFormState {
	mode: ChatAIMode;
	input: string;
	cleared: boolean;
	draftStatus: 'pending' | 'approved' | 'discarded';
	promptIdlePersona: string;
	promptIdlePersonaStyle: string;
	promptIdlePersonaBoundaries: string;
	replyWhenOnline: boolean;
	autoReplyEnabled: boolean;
	threatSensitivity: ThreatSensitivity;
	chatMode: AssistantChatMode;
}

export class ChatAIBlueprint {
	readonly quickPrompts = [
		'Ringkas chat hari ini',
		'Ada yang urgent?',
		'Pengeluaran minggu ini',
		'Buat draf balasan'
	];

	readonly sensitivityOptions: ThreatSensitivity[] = ['Rendah', 'Sedang', 'Tinggi'];
	readonly chatModeOptions: AssistantChatMode[] = ['Tanya jawab', 'Proaktif'];

	createDefaultForm(): ChatAIFormState {
		return {
			mode: 'chat',
			input: '',
			cleared: false,
			draftStatus: 'pending',
			promptIdlePersona:
				'Kamu asistenku saat aku tidak aktif. Perkenalkan diri sebagai asisten Nadia, sampaikan bahwa Nadia sedang tidak bisa membalas, dan tawarkan meneruskan pesan.',
			promptIdlePersonaStyle:
				'Santai, sopan, singkat. Bahasa Indonesia sehari-hari, akrab ke teman dekat, formal ke atasan dan klien. Maksimal dua kalimat.',
			promptIdlePersonaBoundaries:
				'Jangan membahas uang, janji temu, atau data pribadi. Jangan menyetujui atau menolak permintaan apa pun. Kalau ada yang mendesak atau mengancam, jangan balas dan beri tahu aku.',
			replyWhenOnline: false,
			autoReplyEnabled: false,
			threatSensitivity: 'Sedang',
			chatMode: 'Tanya jawab'
		};
	}

	buildReply(question: string): CustomUserTurn {
		const q = question.toLowerCase();
		let answer =
			'Pertanyaanmu sudah diterima (prototipe lokal). Saat backend aktif, aku akan menjawab langsung dari chat yang kamu izinkan.';
		if (q.includes('urgent')) {
			answer = 'Saat ini ada 3 chat urgent: Adik (minta jemput), Pak Danang (pindah divisi), dan Client.';
		} else if (q.includes('pengeluaran') || q.includes('uang')) {
			answer = 'Total pengeluaran 7 hari terakhir Rp480.000 dengan pemasukan Rp1.250.000 (selisih +Rp770.000).';
		} else if (q.includes('ringkas')) {
			answer = 'Hari ini masuk 128 pesan. Prioritas utama: jemput Ibu jam 5 dan selesaikan revisi Proyek KP sebelum Jumat.';
		} else if (q.includes('draf')) {
			answer = 'Draf saran: “Siap, terima kasih kabarnya. Aku segera tindak lanjuti ya.”';
		}
		const now = new Date();
		const time = `${String(now.getHours()).padStart(2, '0')}.${String(now.getMinutes()).padStart(2, '0')}`;
		return { id: `turn-${Date.now()}`, question, time, answer };
	}
}
