<script lang="ts">
	import type { PageProps } from './$types';
	import { globalState } from '$lib/state/global.svelte';
	import { PengaturanPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new PengaturanPageState();
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h1 class="m-0 text-[24px] font-bold">Pengaturan</h1>
		<span class="text-[13px] text-murot-primary">● Merekam</span>
	</div>

	<div class="grid grid-cols-3 items-start gap-3.5">
		<!-- Column 1 -->
		<div class="flex min-w-0 flex-col gap-2.5">
			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Profil</b>
				<span class="text-[13px] text-murot-muted">Data akun yang kamu pakai untuk masuk.</span>
				<div class="flex flex-col gap-1">
					<span class="text-[13px] font-semibold">Nama tampilan</span>
					<input type="text" aria-label="Nama tampilan" class="murot-input" bind:value={pageState.form.displayName} />
				</div>
				<div class="flex flex-col gap-1">
					<span class="text-[13px] font-semibold">Email</span>
					<input type="email" aria-label="Email" class="murot-input" bind:value={pageState.form.email} />
				</div>
				<div class="flex flex-col gap-1">
					<span class="text-[13px] font-semibold">Nomor telepon</span>
					<input type="tel" aria-label="Nomor telepon" class="murot-input" bind:value={pageState.form.phone} />
				</div>
				<span class="text-[12px] text-murot-muted">Email dan nomor baru perlu diverifikasi dengan kode.</span>
				<button type="button" class="murot-btn murot-btn-primary" onclick={() => pageState.saveProfile()}>
					Simpan profil
				</button>
			</div>

			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Privasi</b>
				<a href="/relasi" class="murot-btn murot-btn-secondary">Kelola pengecualian</a>
				<span class="text-[13px] text-murot-muted">Semua izin mati secara bawaan.</span>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-[13px] text-murot-ink">Izin media foto</span>
					<label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
						<input type="checkbox" aria-label="Izin media foto" bind:checked={pageState.form.izinFoto} />
						{pageState.form.izinFoto ? 'Nyala' : 'Mati'}
					</label>
				</div>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-[13px] text-murot-ink">Izin media video</span>
					<label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
						<input type="checkbox" aria-label="Izin media video" bind:checked={pageState.form.izinVideo} />
						{pageState.form.izinVideo ? 'Nyala' : 'Mati'}
					</label>
				</div>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-[13px] text-murot-ink">Izin media dokumen</span>
					<label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
						<input type="checkbox" aria-label="Izin media dokumen" bind:checked={pageState.form.izinDokumen} />
						{pageState.form.izinDokumen ? 'Nyala' : 'Mati'}
					</label>
				</div>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-[13px] text-murot-ink">Izin media rekaman</span>
					<label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
						<input type="checkbox" aria-label="Izin media rekaman" bind:checked={pageState.form.izinRekaman} />
						{pageState.form.izinRekaman ? 'Nyala' : 'Mati'}
					</label>
				</div>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-[13px] text-murot-ink">Catat transaksi</span>
					<label class="inline-flex min-h-[32px] cursor-pointer items-center gap-1.5 text-[12px]">
						<input type="checkbox" aria-label="Catat transaksi" bind:checked={pageState.form.catatTransaksi} />
						{pageState.form.catatTransaksi ? 'Nyala' : 'Mati'}
					</label>
				</div>
				<span class="text-[13px] text-murot-muted">Butuh izin media foto atau dokumen.</span>
			</div>

			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Deteksi spam &amp; ancaman</b>
				<div class="flex flex-wrap items-center justify-start gap-2">
					{#each pageState.blueprint.sensitivityLevels as lvl (lvl)}
						<button
							type="button"
							class="murot-btn {pageState.form.sensitivity === lvl ? 'murot-btn-primary' : 'murot-btn-secondary'}"
							onclick={() => pageState.setSensitivity(lvl)}
						>
							{lvl}
						</button>
					{/each}
				</div>
			</div>
		</div>

		<!-- Column 2 -->
		<div class="flex min-w-0 flex-col gap-2.5">
			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Bobot kepentingan chat</b>
				<span class="text-[13px] text-murot-muted">
					Isi 1–10 per jenis obrolan. Dipakai untuk mengurutkan chat di dashboard.
				</span>
				{#each pageState.form.chatWeights as item (item.key)}
					<div class="flex flex-nowrap items-center justify-between gap-2">
						<span class="text-[13px] text-murot-ink">{item.key}</span>
						<input
							type="number"
							min="1"
							max="10"
							aria-label="Bobot {item.key}"
							bind:value={item.value}
							class="box-border min-h-[44px] w-16 rounded-[10px] border border-murot-border px-2 font-sans text-[13px]"
						/>
					</div>
				{/each}
				<div class="flex items-center justify-between gap-2">
					<b class="font-bold">Total</b>
					<b class="font-bold">{pageState.chatTotal} / 70</b>
				</div>
			</div>

			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Bobot kepentingan relasi</b>
				<span class="text-[13px] text-murot-muted">
					Isi 1–10 per jenis relasi. Dipakai untuk menentukan seberapa penting chat dari tiap relasi di dashboard.
				</span>
				{#each pageState.form.relationWeights as item (item.key)}
					<div class="flex flex-nowrap items-center justify-between gap-2">
						<span class="text-[13px] text-murot-ink">{item.key}</span>
						<input
							type="number"
							min="1"
							max="10"
							aria-label="Bobot {item.key}"
							bind:value={item.value}
							class="box-border min-h-[44px] w-16 rounded-[10px] border border-murot-border px-2 font-sans text-[13px]"
						/>
					</div>
				{/each}
				<div class="flex items-center justify-between gap-2">
					<b class="font-bold">Total</b>
					<b class="font-bold">{pageState.relationTotal} / 70</b>
				</div>
			</div>
		</div>

		<!-- Column 3 -->
		<div class="flex min-w-0 flex-col gap-2.5">
			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Kredensial</b>
				<span class="text-[13px] text-murot-muted">Password dan API key dikelola di halaman terpisah.</span>
				<a href="/kredensial" class="murot-btn murot-btn-secondary">Kelola kredensial ›</a>
			</div>

			<div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Sesi WhatsApp</b>
				<span class="text-[13px] {globalState.pairingStatus === 'Paired' ? 'text-murot-primary' : 'text-murot-warn'}">
					{globalState.pairingStatus === 'Paired'
						? 'Tersambung sejak 17 Des 08.00'
						: 'Belum tersambung (Unpaired)'}
				</span>
				<button type="button" class="murot-btn murot-btn-secondary" onclick={() => pageState.disconnectPairing()}>
					Putuskan pairing
				</button>
				<button type="button" class="murot-btn murot-btn-secondary" onclick={() => pageState.repairWhatsapp()}>
					Pairing ulang
				</button>
				<button type="button" class="murot-btn murot-btn-secondary" onclick={() => pageState.logoutAccount()}>
					Keluar akun
				</button>
				<button type="button" class="murot-btn murot-btn-primary" onclick={() => pageState.saveSettings()}>
					Simpan pengaturan
				</button>
			</div>
		</div>
	</div>
</div>
