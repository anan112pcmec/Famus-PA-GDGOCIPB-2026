<script lang="ts">
	import type { PageProps } from './$types';
	import { AsistenPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new AsistenPageState();
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h1 class="m-0 text-[24px] font-bold">Asisten</h1>
		<span class="text-[13px] text-murot-primary">● Merekam</span>
	</div>

	<div class="grid grid-cols-[1.3fr_1fr] items-start gap-3.5">
		<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<b class="font-bold">Asisten AI</b>
				<a
					href="/chat-ai"
					class="inline-flex min-h-[44px] items-center text-[13px] font-semibold no-underline"
				>
					Buka chat penuh ›
				</a>
			</div>

			{#each pageState.messages as msg (msg.id)}
				{#if msg.role === 'user'}
					<div class="self-end rounded-[10px] border border-murot-border bg-murot-bg p-2.5 text-[13px]">
						{msg.text}
					</div>
				{:else if msg.role === 'assistant'}
					<span class="text-[13px] text-murot-ink">{msg.text}</span>
				{:else}
					<div class="rounded-[10px] border border-murot-border p-2.5 text-[13px]">
						{msg.text}
						{#if pageState.view.draftStatus === 'approved'}
							<div class="mt-1 text-[11px] font-bold text-murot-primary">
								✓ DISETUJUI &amp; DIKIRIM
							</div>
						{/if}
					</div>
					<div class="flex flex-wrap items-center justify-between gap-2">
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
					</div>
				{/if}
			{/each}

			<input
				aria-label="Tanya soal chat kamu"
				placeholder="Tanya soal chat kamu"
				class="murot-input"
				bind:value={pageState.view.questionInput}
				onkeydown={(e) => {
					if (e.key === 'Enter') pageState.sendQuestion();
				}}
			/>
			<button
				type="button"
				class="murot-btn murot-btn-secondary"
				onclick={() => pageState.sendQuestion()}
			>
				Kirim
			</button>
		</div>

		<div class="flex min-w-0 flex-col gap-2.5">
			<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Persona &amp; balasan</b>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-[13px] text-murot-ink">Balas otomatis saat tidak aktif</span>
					<label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
						<input
							type="checkbox"
							aria-label="Balas otomatis saat tidak aktif"
							bind:checked={pageState.view.autoReplyIdle}
						/>
						{pageState.view.autoReplyIdle ? 'Nyala' : 'Mati'}
					</label>
				</div>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-[13px] text-murot-ink">Boleh balas saat saya online</span>
					<label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
						<input
							type="checkbox"
							aria-label="Boleh balas saat saya online"
							bind:checked={pageState.view.replyWhenOnline}
						/>
						{pageState.view.replyWhenOnline ? 'Nyala' : 'Mati'}
					</label>
				</div>
				<textarea
					aria-label="Persona dan gaya bahasa"
					placeholder="Persona dan gaya bahasa"
					class="min-h-24 resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px]"
					bind:value={pageState.view.personaText}
				></textarea>
				<textarea
					aria-label="Batasan balasan"
					placeholder="Batasan balasan"
					class="min-h-[72px] resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px]"
					bind:value={pageState.view.boundariesText}
				></textarea>
				<button
					type="button"
					class="murot-btn murot-btn-primary"
					onclick={() => pageState.savePrompt()}
				>
					Simpan prompt
				</button>
			</div>
		</div>
	</div>
</div>
