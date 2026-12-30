<script lang="ts">
	import type { PageProps } from './$types';
	import { ChatAIPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new ChatAIPageState();
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

{#if pageState.view.mode === 'chat'}
	<div class="flex min-h-0 min-w-0 flex-1 flex-col bg-murot-bg">
		<div class="flex flex-wrap items-center justify-between gap-2 border-b border-murot-border bg-white px-4 py-3">
			<div>
				<h1 class="m-0 text-[22px] font-bold">Asisten AI</h1>
				<span class="text-[12px] text-murot-ink-muted">
					Percakapan tidak disimpan dan hilang saat halaman dimuat ulang.
				</span>
			</div>
			<div class="flex gap-2">
				<button
					type="button"
					class="murot-btn murot-btn-secondary"
					onclick={() => pageState.clearConversation()}
				>
					Bersihkan
				</button>
				<button
					type="button"
					class="murot-btn murot-btn-secondary gap-1.5"
					onclick={() => pageState.openEdit()}
				>
					✎ Edit asisten AI
				</button>
			</div>
		</div>

		<div class="flex min-h-0 flex-1 flex-col-reverse overflow-auto">
			<div class="flex flex-col gap-2.5 p-3.5">
				{#if !pageState.view.cleared}
					<div class="max-w-[75%] self-end rounded-[10px] bg-murot-primary-soft px-3 py-2 text-[14px]">
						Ada yang penting hari ini? <span class="text-[11px] text-murot-muted">13.20</span>
					</div>

					<div class="flex max-w-[85%] flex-col gap-2 self-start rounded-[10px] border border-murot-border bg-white px-3 py-2.5 text-[14px] leading-[1.5]">
						<span>Ada 3 hal yang perlu kamu lihat:</span>
						<ol class="m-0 list-decimal pl-5">
							<li class="my-0.5"><b class="font-bold">Ibu</b> minta dijemput jam 5. Urgent.</li>
							<li class="my-0.5"><b class="font-bold">Grup Proyek KP</b> revisi dikumpul Jumat.</li>
							<li class="my-0.5"><b class="font-bold">Toko Sinar</b> menunggu pembayaran.</li>
						</ol>
						<div class="flex flex-wrap gap-1.5">
							<span class="rounded-full border border-murot-border bg-murot-bg px-2 py-0.5 text-[11px] text-murot-muted">Ibu · 15.40</span>
							<span class="rounded-full border border-murot-border bg-murot-bg px-2 py-0.5 text-[11px] text-murot-muted">Grup Proyek KP · 11.05</span>
							<span class="rounded-full border border-murot-border bg-murot-bg px-2 py-0.5 text-[11px] text-murot-muted">Toko Sinar · 09.12</span>
						</div>
					</div>

					<div class="max-w-[75%] self-end rounded-[10px] bg-murot-primary-soft px-3 py-2 text-[14px]">
						Buatin balasan buat Raka, bilang revisinya aku kirim sebelum jam 3
						<span class="text-[11px] text-murot-muted">13.22</span>
					</div>

					<div class="flex max-w-[85%] flex-col gap-2 self-start rounded-[10px] border border-murot-border bg-white px-3 py-2.5 text-[14px] leading-[1.5]">
						<span>Ini drafnya. Belum kukirim, menunggu persetujuanmu.</span>
						{#if pageState.view.draftStatus !== 'discarded'}
							<div class="flex flex-col gap-2 rounded-[10px] border border-murot-border bg-murot-bg p-2.5">
								<span
									class="text-[11px] font-bold {pageState.view.draftStatus === 'approved' ? 'text-murot-primary' : 'text-murot-warn'}"
								>
									{pageState.view.draftStatus === 'approved' ? 'DISETUJUI · TERKIRIM' : 'DRAF · BELUM DIKIRIM'}
								</span>
								<span>Siap bro, revisinya kukirim sebelum jam 3 ya.</span>
								{#if pageState.view.draftStatus === 'pending'}
									<div class="flex flex-wrap gap-2">
										<button
											type="button"
											class="murot-btn murot-btn-primary"
											onclick={() => pageState.approveDraft()}
										>
											Setujui &amp; kirim
										</button>
										<button
											type="button"
											class="murot-btn murot-btn-secondary"
											onclick={() => pageState.editDraft()}
										>
											Ubah
										</button>
										<button
											type="button"
											class="murot-btn murot-btn-secondary"
											onclick={() => pageState.discardDraft()}
										>
											Buang
										</button>
									</div>
								{/if}
							</div>
						{/if}
						<div class="flex flex-wrap gap-1.5">
							<span class="rounded-full border border-murot-border bg-murot-bg px-2 py-0.5 text-[11px] text-murot-muted">Raka · 13.06</span>
						</div>
					</div>

					<div class="max-w-[75%] self-end rounded-[10px] bg-murot-primary-soft px-3 py-2 text-[14px]">
						Berapa pengeluaranku minggu ini? <span class="text-[11px] text-murot-muted">13.25</span>
					</div>

					<div class="flex max-w-[85%] flex-col gap-2 self-start rounded-[10px] border border-murot-border bg-white px-3 py-2.5 text-[14px] leading-[1.5]">
						<span>
							Dalam 7 hari terakhir, pengeluaran kamu <b class="font-bold">Rp480.000</b> dan pemasukan
							<b class="font-bold">Rp1.250.000</b>, jadi saldo bersih <b class="font-bold">+Rp770.000</b>.
						</span>
						<div class="flex flex-wrap gap-1.5">
							<span class="rounded-full border border-murot-border bg-murot-bg px-2 py-0.5 text-[11px] text-murot-muted">Keuangan · 7 hari</span>
							<span class="rounded-full border border-murot-border bg-murot-bg px-2 py-0.5 text-[11px] text-murot-muted">Transaksi tercatat otomatis</span>
						</div>
						<div class="flex flex-wrap gap-2">
							<a href="/keuangan" class="murot-btn murot-btn-secondary">Lihat rincian</a>
						</div>
					</div>
				{:else if pageState.extraTurns.length === 0}
					<div class="py-8 text-center text-[13px] text-murot-muted">
						Percakapan dibersihkan. Mulai tanya sesuatu di bawah.
					</div>
				{/if}

				{#each pageState.extraTurns as turn (turn.id)}
					<div class="max-w-[75%] self-end rounded-[10px] bg-murot-primary-soft px-3 py-2 text-[14px]">
						{turn.question} <span class="text-[11px] text-murot-muted">{turn.time}</span>
					</div>
					<div class="max-w-[85%] self-start rounded-[10px] border border-murot-border bg-white px-3 py-2.5 text-[14px] leading-[1.5]">
						{turn.answer}
					</div>
				{/each}
			</div>
		</div>

		<div class="flex flex-col gap-2 border-t border-murot-border bg-white px-3.5 py-2.5">
			<div class="flex gap-2 overflow-x-auto pb-0.5">
				{#each pageState.blueprint.quickPrompts as prompt (prompt)}
					<button
						type="button"
						class="murot-btn murot-btn-secondary whitespace-nowrap font-medium"
						onclick={() => pageState.sendPrompt(prompt)}
					>
						{prompt}
					</button>
				{/each}
			</div>
			<div class="flex gap-2">
				<input
					aria-label="Tanya soal chat kamu"
					placeholder="Tanya soal chat kamu"
					class="murot-input min-w-0 flex-1"
					bind:value={pageState.view.input}
					onkeydown={(e) => {
						if (e.key === 'Enter') pageState.sendPrompt();
					}}
				/>
				<button
					type="button"
					class="murot-btn murot-btn-primary"
					onclick={() => pageState.sendPrompt()}
				>
					Kirim
				</button>
			</div>
			<span class="text-[11px] text-murot-muted">
				AI membaca chat yang kamu izinkan. Balasan baru dikirim setelah kamu setujui.
			</span>
		</div>
	</div>
{:else}
	<div class="flex min-h-0 min-w-0 flex-1 flex-col bg-murot-bg">
		<div class="flex items-center gap-2 border-b border-murot-border bg-white px-4 py-2.5">
			<button
				type="button"
				aria-label="Kembali ke chat"
				onclick={() => pageState.openChat()}
				class="cursor-pointer border-0 bg-transparent p-2.5 text-[22px] text-murot-ink"
			>
				‹
			</button>
			<div>
				<b class="font-bold">Edit asisten AI</b><br />
				<span class="text-[11px] text-murot-ink-muted">Atur cara asisten membalas dan menilai chat</span>
			</div>
		</div>

		<div class="flex min-h-0 flex-1 flex-col gap-3.5 overflow-auto p-4">
			<div class="grid grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)] items-start gap-3.5">
				<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
					<b class="font-bold">Persona saat tidak aktif</b>
					<div class="flex flex-col gap-1">
						<span class="text-[13px] font-semibold">Persona</span>
						<span class="text-[12px] text-murot-muted">prompt_idle_persona</span>
						<textarea
							aria-label="Persona"
							rows="4"
							bind:value={pageState.view.promptIdlePersona}
							class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"
						></textarea>
					</div>
					<div class="flex flex-col gap-1">
						<span class="text-[13px] font-semibold">Gaya bahasa</span>
						<span class="text-[12px] text-murot-muted">prompt_idle_persona_style</span>
						<textarea
							aria-label="Gaya bahasa"
							rows="3"
							bind:value={pageState.view.promptIdlePersonaStyle}
							class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"
						></textarea>
					</div>
					<div class="flex flex-col gap-1">
						<span class="text-[13px] font-semibold">Batasan</span>
						<span class="text-[12px] text-murot-muted">prompt_idle_persona_boundaries</span>
						<textarea
							aria-label="Batasan"
							rows="4"
							bind:value={pageState.view.promptIdlePersonaBoundaries}
							class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5] text-murot-ink"
						></textarea>
					</div>
				</div>

				<div class="flex min-w-0 flex-col gap-3.5">
					<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
						<b class="font-bold">Balasan</b>
						<div class="flex flex-nowrap items-center justify-between gap-2">
							<div class="flex min-w-0 flex-col gap-0.5">
								<span class="text-[13px] font-semibold">Balas saat saya online</span>
								<span class="text-[12px] text-murot-muted">reply_when_online</span>
								<span class="text-[12px] text-murot-muted">Asisten boleh membalas walau kamu sedang online.</span>
							</div>
							<label class="inline-flex min-h-[44px] flex-none cursor-pointer items-center gap-1.5 text-[12px]">
								<input
									type="checkbox"
									aria-label="Balas saat saya online"
									bind:checked={pageState.view.replyWhenOnline}
								/>
								Boleh
							</label>
						</div>
						<div class="border-t border-murot-surface-muted"></div>
						<div class="flex flex-nowrap items-center justify-between gap-2">
							<div class="flex min-w-0 flex-col gap-0.5">
								<span class="text-[13px] font-semibold">Balas otomatis saat tidak aktif</span>
								<span class="text-[12px] text-murot-muted">auto_reply_enabled</span>
								<span class="text-[12px] text-murot-muted">Persona di bawah dipakai saat opsi ini aktif.</span>
							</div>
							<label class="inline-flex min-h-[44px] flex-none cursor-pointer items-center gap-1.5 text-[12px]">
								<input
									type="checkbox"
									aria-label="Balas otomatis saat tidak aktif"
									bind:checked={pageState.view.autoReplyEnabled}
								/>
								Boleh
							</label>
						</div>
					</div>

					<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
						<b class="font-bold">Sensitivitas &amp; mode</b>
						<div class="flex flex-col gap-1">
							<span class="text-[13px] font-semibold">Sensitivitas ancaman saat ini</span>
							<span class="text-[12px] text-murot-muted">threat_sensitivity</span>
							<div class="flex flex-wrap gap-2">
								{#each pageState.blueprint.sensitivityOptions as opt (opt)}
									<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]">
										<input
											type="radio"
											name="ts"
											aria-label={opt}
											value={opt}
											bind:group={pageState.view.threatSensitivity}
										/>
										{opt}
									</label>
								{/each}
							</div>
							<span class="text-[12px] text-murot-muted">
								Makin tinggi, makin mudah pesan ditandai sebagai ancaman.
							</span>
						</div>

						<div class="flex flex-col gap-1">
							<span class="text-[13px] font-semibold">Mode chatting</span>
							<span class="text-[12px] text-murot-muted">chat_mode</span>
							<div class="flex flex-wrap gap-2">
								{#each pageState.blueprint.chatModeOptions as opt (opt)}
									<label class="inline-flex min-h-[44px] cursor-pointer items-center gap-1.5 rounded-[10px] border border-murot-border bg-white px-3 text-[13px]">
										<input
											type="radio"
											name="cm"
											aria-label={opt}
											value={opt}
											bind:group={pageState.view.chatMode}
										/>
										{opt}
									</label>
								{/each}
							</div>
							<span class="text-[12px] text-murot-muted">
								Tanya jawab: AI menjawab saat ditanya. Proaktif: AI juga menawarkan saran, draf, dan peringatan.
							</span>
						</div>
					</div>
				</div>
			</div>

			<div class="flex flex-wrap justify-end gap-2">
				<button
					type="button"
					class="murot-btn murot-btn-secondary"
					onclick={() => pageState.openChat()}
				>
					Batal
				</button>
				<button
					type="button"
					class="murot-btn murot-btn-primary"
					onclick={() => pageState.saveAssistant()}
				>
					Simpan asisten
				</button>
			</div>
		</div>
	</div>
{/if}
