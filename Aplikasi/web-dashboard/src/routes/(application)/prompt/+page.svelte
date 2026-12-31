<script lang="ts">
	import type { PageProps } from './$types';
	import { PromptPageState } from './state.svelte';
	import { UsersDataState } from '#lib/state/global.svelte.ts';

	let { data }: PageProps = $props();
	const pageState = new PromptPageState();

	if (UsersDataState.ucp?.threat_level_prompt) {
		pageState.view.threatLow = UsersDataState.ucp.threat_level_prompt;
	}
	if (UsersDataState.ucp?.chat_type_prompt) {
		pageState.view.typeSpam = UsersDataState.ucp.chat_type_prompt;
	}
	if (UsersDataState.ucp?.transaction_prompt) {
		pageState.view.txIncluded = UsersDataState.ucp.transaction_prompt;
	}

	async function savePrompt() {
		pageState.view.dirty = false;
		await UsersDataState.UpdateUserConstraintPrompt({
			user_id: UsersDataState.u?.id,
			threat_level_prompt: pageState.view.threatLow,
			chat_type_prompt: pageState.view.typeSpam,
			transaction_prompt: pageState.view.txIncluded
		});
	}
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h1 class="m-0 text-[24px] font-bold">Prompt</h1>
		<span class="text-[13px] {pageState.view.dirty ? 'text-murot-warn' : 'text-murot-primary'}">
			● {pageState.view.dirty ? 'Belum disimpan' : 'Tersimpan'}
		</span>
	</div>

	<span class="text-[13px] text-murot-muted">
		Ajarkan asisten cara kamu menilai chat. Prompt ini dipakai saat meringkas, mengurutkan prioritas, dan mendeteksi risiko.
	</span>

	<div class="flex flex-wrap gap-2">
		<button
			type="button"
			class="murot-btn {pageState.view.activeTab === 'threat' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
			onclick={() => pageState.setTab('threat')}
		>
			Level ancaman
		</button>
		<button
			type="button"
			class="murot-btn {pageState.view.activeTab === 'chat_type' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
			onclick={() => pageState.setTab('chat_type')}
		>
			Tipe chat
		</button>
		<button
			type="button"
			class="murot-btn {pageState.view.activeTab === 'transaction' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
			onclick={() => pageState.setTab('transaction')}
		>
			Transaksi
		</button>
	</div>

	{#if pageState.view.activeTab === 'threat'}
		<div class="grid grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)] items-start gap-3.5">
			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<div class="flex flex-col gap-0.5">
					<b class="font-bold">threat_level_prompt</b>
					<span class="text-[13px] text-murot-muted">Jelaskan seperti apa ancaman low, medium, dan high menurut kamu.</span>
				</div>

				<div class="flex flex-col gap-1.5">
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-murot-primary">■ LOW · Rendah</span>
						<span class="text-[12px] text-murot-muted">Aksi: tandai saja</span>
					</div>
					<textarea aria-label="Level low" rows="4" bind:value={pageState.view.threatLow} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-col gap-1.5">
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-murot-warn">■ MEDIUM · Sedang</span>
						<span class="text-[12px] text-murot-muted">Aksi: beri peringatan</span>
					</div>
					<textarea aria-label="Level medium" rows="4" bind:value={pageState.view.threatMedium} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-col gap-1.5">
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-murot-danger">■ HIGH · Tinggi</span>
						<span class="text-[12px] text-murot-muted">Aksi: notifikasi segera</span>
					</div>
					<textarea aria-label="Level high" rows="4" bind:value={pageState.view.threatHigh} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-col gap-1.5">
					<span class="text-[13px] font-semibold">Pengecualian</span>
					<textarea aria-label="Pengecualian ancaman" rows="3" bind:value={pageState.view.threatException} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-wrap justify-end gap-2">
					<button type="button" class="murot-btn murot-btn-secondary" onclick={() => pageState.resetDefaults()}>Reset ke bawaan</button>
					<button type="button" class="murot-btn murot-btn-primary" onclick={savePrompt}>Simpan prompt</button>
				</div>
			</div>

			<div class="flex flex-col gap-3.5">
				<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
					<b class="font-bold">Uji prompt</b>
					<span class="text-[13px] text-murot-muted">Coba satu pesan untuk lihat bagaimana asisten menilainya.</span>
					<input aria-label="Contoh pesan" class="murot-input" bind:value={pageState.view.threatSample} />
					<button type="button" class="murot-btn murot-btn-primary" onclick={() => pageState.runTest('threat')}>Uji</button>
					<div class="flex flex-col gap-1 rounded-[10px] border border-murot-border bg-murot-bg p-2.5 text-[13px]">
						<span class="text-[11px] font-bold" style="color:{pageState.threatResult.color}">{pageState.threatResult.badge}</span>
						<span>{pageState.threatResult.summary}</span>
						<span class="text-murot-muted">{pageState.threatResult.action}</span>
					</div>
				</div>
				<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
					<b class="font-bold">Tips menulis</b>
					<span class="text-[13px] text-murot-muted">• Tulis dengan contoh nyata dari chat yang pernah kamu terima.</span>
					<span class="text-[13px] text-murot-muted">• Sebut tindakan yang diminta (OTP, transfer, klik link).</span>
					<span class="text-[13px] text-murot-muted">• Pisahkan batas medium dan high dengan jelas.</span>
				</div>
			</div>
		</div>
	{:else if pageState.view.activeTab === 'chat_type'}
		<div class="grid grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)] items-start gap-3.5">
			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<div class="flex flex-col gap-0.5">
					<b class="font-bold">chat_type_prompt</b>
					<span class="text-[13px] text-murot-muted">Jelaskan tipe obrolan menurut kamu, karena tiap orang punya batas yang beda.</span>
				</div>

				<div class="flex flex-col gap-1.5">
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-murot-danger">■ SPAM</span>
						<span class="text-[12px] text-murot-muted">Disembunyikan dari prioritas</span>
					</div>
					<textarea aria-label="Tipe spam" rows="4" bind:value={pageState.view.typeSpam} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-col gap-1.5">
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-murot-blue">■ CURHAT</span>
						<span class="text-[12px] text-murot-muted">Prioritas tinggi, nada empati</span>
					</div>
					<textarea aria-label="Tipe curhat" rows="4" bind:value={pageState.view.typeCurhat} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-col gap-1.5">
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-murot-primary">■ PEKERJAAN</span>
						<span class="text-[12px] text-murot-muted">Prioritas sesuai tenggat</span>
					</div>
					<textarea aria-label="Tipe pekerjaan" rows="4" bind:value={pageState.view.typePekerjaan} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				{#each pageState.view.customTypes as ct (ct.id)}
					<div class="flex flex-col gap-1.5">
						<div class="flex items-center justify-between gap-2">
							<span class="text-[11px] font-bold text-murot-ink">■ {ct.label}</span>
							<span class="text-[12px] text-murot-muted">{ct.note}</span>
						</div>
						<textarea aria-label={ct.label} rows="3" bind:value={ct.text} oninput={() => pageState.markDirty()} placeholder="Jelaskan kriteria tipe ini..." class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
					</div>
				{/each}

				<button type="button" class="murot-btn murot-btn-secondary self-start" onclick={() => pageState.addCustomType()}>
					+ Tambah tipe sendiri
				</button>

				<div class="flex flex-wrap justify-end gap-2">
					<button type="button" class="murot-btn murot-btn-secondary" onclick={() => pageState.resetDefaults()}>Reset ke bawaan</button>
					<button type="button" class="murot-btn murot-btn-primary" onclick={savePrompt}>Simpan prompt</button>
				</div>
			</div>

			<div class="flex flex-col gap-3.5">
				<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
					<b class="font-bold">Uji prompt</b>
					<span class="text-[13px] text-murot-muted">Coba satu pesan untuk lihat bagaimana asisten menilainya.</span>
					<input aria-label="Contoh pesan" class="murot-input" bind:value={pageState.view.typeSample} />
					<button type="button" class="murot-btn murot-btn-primary" onclick={() => pageState.runTest('chat_type')}>Uji</button>
					<div class="flex flex-col gap-1 rounded-[10px] border border-murot-border bg-murot-bg p-2.5 text-[13px]">
						<span class="text-[11px] font-bold" style="color:{pageState.typeResult.color}">{pageState.typeResult.badge}</span>
						<span>{pageState.typeResult.summary}</span>
						<span class="text-murot-muted">{pageState.typeResult.action}</span>
					</div>
				</div>
				<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
					<b class="font-bold">Tips menulis</b>
					<span class="text-[13px] text-murot-muted">• Beri contoh kata atau situasi, bukan hanya definisi.</span>
					<span class="text-[13px] text-murot-muted">• Sebut grup atau kontak yang selalu masuk tipe tertentu.</span>
					<span class="text-[13px] text-murot-muted">• Tulis juga yang bukan tipe itu, supaya tidak salah tebak.</span>
				</div>
			</div>
		</div>
	{:else}
		<div class="grid grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)] items-start gap-3.5">
			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<div class="flex flex-col gap-0.5">
					<b class="font-bold">transaction_prompt</b>
					<span class="text-[13px] text-murot-muted">Jelaskan apa yang dianggap transaksi menurut kamu.</span>
				</div>

				<div class="flex flex-col gap-1.5">
					<span class="text-[13px] font-semibold">Yang dihitung transaksi</span>
					<textarea aria-label="Yang dihitung transaksi" rows="4" bind:value={pageState.view.txIncluded} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-col gap-1.5">
					<span class="text-[13px] font-semibold">Yang bukan transaksi</span>
					<textarea aria-label="Yang bukan transaksi" rows="4" bind:value={pageState.view.txExcluded} oninput={() => pageState.markDirty()} class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"></textarea>
				</div>

				<div class="flex flex-col gap-1.5">
					<span class="text-[13px] font-semibold">Data yang dicatat</span>
					<div class="flex flex-wrap gap-2">
						<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]"><input type="checkbox" aria-label="Nominal" bind:checked={pageState.view.txFields.nominal} onchange={() => pageState.markDirty()} /> Nominal</label>
						<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]"><input type="checkbox" aria-label="Arah masuk/keluar" bind:checked={pageState.view.txFields.arah} onchange={() => pageState.markDirty()} /> Arah masuk/keluar</label>
						<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]"><input type="checkbox" aria-label="Pihak terkait" bind:checked={pageState.view.txFields.pihak} onchange={() => pageState.markDirty()} /> Pihak terkait</label>
						<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]"><input type="checkbox" aria-label="Keperluan" bind:checked={pageState.view.txFields.keperluan} onchange={() => pageState.markDirty()} /> Keperluan</label>
						<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]"><input type="checkbox" aria-label="Tanggal" bind:checked={pageState.view.txFields.tanggal} onchange={() => pageState.markDirty()} /> Tanggal</label>
						<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]"><input type="checkbox" aria-label="Status lunas" bind:checked={pageState.view.txFields.lunas} onchange={() => pageState.markDirty()} /> Status lunas</label>
					</div>
					<span class="text-[12px] text-murot-muted">Hasilnya otomatis masuk ke halaman Keuangan.</span>
				</div>

				<div class="flex flex-wrap justify-end gap-2">
					<button type="button" class="murot-btn murot-btn-secondary" onclick={() => pageState.resetDefaults()}>Reset ke bawaan</button>
					<button type="button" class="murot-btn murot-btn-primary" onclick={savePrompt}>Simpan prompt</button>
				</div>
			</div>

			<div class="flex flex-col gap-3.5">
				<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
					<b class="font-bold">Uji prompt</b>
					<span class="text-[13px] text-murot-muted">Coba satu pesan untuk lihat bagaimana asisten menilainya.</span>
					<input aria-label="Contoh pesan" class="murot-input" bind:value={pageState.view.txSample} />
					<button type="button" class="murot-btn murot-btn-primary" onclick={() => pageState.runTest('transaction')}>Uji</button>
					<div class="flex flex-col gap-1 rounded-[10px] border border-murot-border bg-murot-bg p-2.5 text-[13px]">
						<span class="text-[11px] font-bold" style="color:{pageState.txResult.color}">{pageState.txResult.badge}</span>
						<span>{pageState.txResult.summary}</span>
						<span class="text-murot-muted">{pageState.txResult.action}</span>
					</div>
				</div>
				<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
					<b class="font-bold">Tips menulis</b>
					<span class="text-[13px] text-murot-muted">• Sebut jenis transaksi yang paling sering kamu alami.</span>
					<span class="text-[13px] text-murot-muted">• Tulis contoh angka yang bukan uang.</span>
					<span class="text-[13px] text-murot-muted">• Pilih data yang mau dicatat, sisanya diabaikan.</span>
				</div>
			</div>
		</div>
	{/if}
</div>
