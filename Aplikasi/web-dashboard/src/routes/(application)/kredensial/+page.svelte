<script lang="ts">
	import type { PageProps } from './$types';
	import { KredensialPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new KredensialPageState();
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex min-w-0 flex-col gap-0">
			<a
				href="/pengaturan"
				class="inline-flex min-h-[44px] items-center text-[13px] font-semibold no-underline"
			>
				‹ Pengaturan
			</a>
			<h1 class="m-0 text-[24px] font-bold">Kredensial</h1>
		</div>
		<span class="text-[13px] text-murot-primary">● Merekam</span>
	</div>

	<span class="text-[13px] text-murot-muted">Kelola password dan API key akun kamu.</span>

	<div class="grid grid-cols-2 items-start gap-3.5">
		<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
			<b class="font-bold">Ubah password</b>
			<span class="text-[13px] text-murot-muted">
				Gunakan password yang belum pernah kamu pakai di tempat lain.
			</span>
			<div class="flex flex-col gap-1">
				<span class="text-[13px] font-semibold">Password saat ini</span>
				<input
					type="password"
					aria-label="Password saat ini"
					placeholder="Password saat ini"
					autocomplete="off"
					class="murot-input"
					bind:value={pageState.form.currentPassword}
				/>
			</div>
			<div class="flex flex-col gap-1">
				<span class="text-[13px] font-semibold">Password baru</span>
				<input
					type="password"
					aria-label="Password baru"
					placeholder="Minimal 8 karakter"
					autocomplete="off"
					class="murot-input"
					bind:value={pageState.form.newPassword}
				/>
			</div>
			<div class="flex flex-col gap-1">
				<span class="text-[13px] font-semibold">Konfirmasi password baru</span>
				<input
					type="password"
					aria-label="Konfirmasi password baru"
					placeholder="Ulangi password baru"
					autocomplete="off"
					class="murot-input"
					bind:value={pageState.form.confirmPassword}
				/>
			</div>
			<span class="text-[12px] text-murot-muted">Setelah diubah, sesi di perangkat lain akan keluar.</span>
			<button type="button" class="murot-btn murot-btn-primary" onclick={() => pageState.changePassword()}>
				Ubah password
			</button>
		</div>

		<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
			<b class="font-bold">API key AI</b>
			<span class="text-[13px] text-murot-muted">Pilih sumber API key yang dipakai asisten.</span>
			<div class="flex flex-wrap items-center justify-start gap-2">
				<button
					type="button"
					class="murot-btn {pageState.form.apiKeySource === 'custom' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
					onclick={() => pageState.setApiKeySource('custom')}
				>
					API key saya
				</button>
				<button
					type="button"
					class="murot-btn {pageState.form.apiKeySource === 'system' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
					onclick={() => pageState.setApiKeySource('system')}
				>
					Buffer sistem
				</button>
			</div>

			<div class="flex flex-col gap-0.5 rounded-[10px] border border-murot-border bg-murot-bg p-2.5">
				<span class="text-[13px] font-semibold">Gemini API key tersimpan</span>
				{#if pageState.form.maskedKey}
					<span class="text-[13px] tracking-[0.02em]">{pageState.form.maskedKey}</span>
					<span class="text-[12px] text-murot-muted">Terenkripsi · {pageState.form.updatedLabel}</span>
				{:else}
					<span class="text-[13px] text-murot-muted">Belum ada API key tersimpan</span>
				{/if}
			</div>

			<div class="flex flex-col gap-1">
				<span class="text-[13px] font-semibold">Ganti API key Gemini</span>
				<input
					type="password"
					aria-label="Ganti API key Gemini"
					placeholder="Tempel API key baru (terenkripsi)"
					autocomplete="off"
					class="murot-input"
					bind:value={pageState.form.newApiKey}
				/>
			</div>
			<span class="text-[12px] text-murot-muted">
				API key tidak pernah ditampilkan penuh. Buffer sistem bisa kena batas pemakaian.
			</span>
			<div class="flex flex-wrap items-center justify-between gap-2">
				<button type="button" class="murot-btn murot-btn-primary" onclick={() => pageState.saveApiKey()}>
					Simpan API key
				</button>
				<button
					type="button"
					class="murot-btn murot-btn-secondary text-murot-danger hover:text-murot-danger"
					onclick={() => pageState.deleteApiKey()}
				>
					Hapus API key
				</button>
			</div>
		</div>
	</div>
</div>
