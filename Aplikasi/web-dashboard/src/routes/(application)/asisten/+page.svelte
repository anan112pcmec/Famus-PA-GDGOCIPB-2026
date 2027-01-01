<script lang="ts">
	import type { PageProps } from './$types';
	import { UsersDataState } from '#lib/state/global.svelte.ts';

	let { data }: PageProps = $props();
	let autoReplyEnabled = $state(UsersDataState.us?.auto_reply_enabled === true);
	let replyWhenOnline = $state(UsersDataState.us?.reply_when_online === true);
	let persona = $state(UsersDataState.us?.idle_persona_description ?? '');
	let style = $state(UsersDataState.us?.idle_persona_style ?? '');
	let boundaries = $state(UsersDataState.us?.idle_persona_boundaries ?? '');
	let statusMessage = $state('');

	async function saveSettings() {
		const status = await UsersDataState.UpdateUserSettings({
			user_id: UsersDataState.u?.id,
			auto_reply_enabled: autoReplyEnabled,
			reply_when_online: replyWhenOnline,
			idle_persona_description: persona || null,
			idle_persona_style: style || null,
			idle_persona_boundaries: boundaries || null
		});
		statusMessage =
			status === 200 ? 'Pengaturan asisten berhasil disimpan.' : `Gagal menyimpan pengaturan (${status}).`;
	}
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h1 class="m-0 text-[24px] font-bold">Asisten</h1>
		<a href="/prompt" class="murot-btn murot-btn-secondary">Atur prompt</a>
	</div>

	<div class="grid grid-cols-[1.3fr_1fr] items-start gap-3.5">
		<section class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
			<h2 class="m-0 text-[16px] font-bold">Percakapan AI</h2>
			<p class="m-0 text-[13px] text-murot-muted">
				Belum ada riwayat percakapan AI yang tersimpan di backend. Data contoh tidak ditampilkan.
			</p>
			<a href="/chat-ai" class="murot-btn murot-btn-secondary self-start">Buka Chat AI</a>
		</section>

		<section class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
			<h2 class="m-0 text-[16px] font-bold">Persona &amp; balasan</h2>
			<label class="flex items-center justify-between gap-2 text-[13px]">
				<span>Balas otomatis saat tidak aktif</span>
				<input type="checkbox" aria-label="Balas otomatis saat tidak aktif" bind:checked={autoReplyEnabled} />
			</label>
			<label class="flex items-center justify-between gap-2 text-[13px]">
				<span>Boleh balas saat saya online</span>
				<input type="checkbox" aria-label="Boleh balas saat saya online" bind:checked={replyWhenOnline} />
			</label>
			<label class="flex flex-col gap-1 text-[13px] font-semibold">
				Persona
				<textarea aria-label="Persona" class="murot-input min-h-24 resize-y font-normal" bind:value={persona}></textarea>
			</label>
			<label class="flex flex-col gap-1 text-[13px] font-semibold">
				Gaya bahasa
				<textarea aria-label="Gaya bahasa" class="murot-input min-h-20 resize-y font-normal" bind:value={style}></textarea>
			</label>
			<label class="flex flex-col gap-1 text-[13px] font-semibold">
				Batasan balasan
				<textarea aria-label="Batasan balasan" class="murot-input min-h-20 resize-y font-normal" bind:value={boundaries}></textarea>
			</label>
			{#if statusMessage}<p role="status" class="m-0 text-[13px] text-murot-muted">{statusMessage}</p>{/if}
			<button type="button" class="murot-btn murot-btn-primary" onclick={saveSettings}>Simpan pengaturan</button>
		</section>
	</div>
</div>
