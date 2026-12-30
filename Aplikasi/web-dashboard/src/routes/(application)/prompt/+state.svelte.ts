import { globalState } from '$lib/state/global.svelte';
import { PromptBlueprint, type PromptFormState, type PromptTab, type TestResult } from './blueprint';

export class PromptPageState {
	blueprint = new PromptBlueprint();
	view = $state<PromptFormState>(this.blueprint.createDefaults());
	threatResult = $state<TestResult>({
		badge: '■ MEDIUM',
		color: '#8a5200',
		summary: 'Hadiah dari nomor tak dikenal.',
		action: 'Aksi: beri peringatan, jangan balas otomatis.'
	});
	typeResult = $state<TestResult>({
		badge: '■ CURHAT',
		color: '#1f5fa8',
		summary: 'Cerita perasaan dari orang dekat.',
		action: 'Aksi: tandai penting, sarankan balasan empati.'
	});
	txResult = $state<TestResult>({
		badge: '− Rp180.000 · TRANSAKSI',
		color: '#8a5200',
		summary: 'Patungan makan, pihak: Raka.',
		action: 'Aksi: catat ke Keuangan, status belum lunas.'
	});

	setTab(tab: PromptTab) {
		this.view.activeTab = tab;
	}

	markDirty() {
		this.view.dirty = true;
	}

	savePrompt() {
		this.view.dirty = false;
		globalState.showToast('Prompt berhasil disimpan');
	}

	resetDefaults() {
		const tab = this.view.activeTab;
		this.view = { ...this.blueprint.createDefaults(), activeTab: tab };
		globalState.showToast('Prompt dikembalikan ke bawaan');
	}

	addCustomType() {
		this.view.customTypes.push({
			id: `ct-${Date.now()}`,
			label: `TIPE_KUSTOM_${this.view.customTypes.length + 1}`,
			note: 'Prioritas kustom',
			text: ''
		});
		this.view.dirty = true;
	}

	runTest(tab: PromptTab) {
		if (tab === 'threat') {
			this.threatResult = this.blueprint.evaluateThreat(this.view.threatSample);
		} else if (tab === 'chat_type') {
			this.typeResult = this.blueprint.evaluateChatType(this.view.typeSample);
		} else {
			this.txResult = this.blueprint.evaluateTransaction(this.view.txSample);
		}
		globalState.showToast('Uji prompt diperbarui');
	}
}
