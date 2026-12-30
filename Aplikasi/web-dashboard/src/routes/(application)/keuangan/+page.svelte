<script lang="ts">
	import type { PageProps } from './$types';
	import { KeuanganPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new KeuanganPageState();
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h1 class="m-0 text-[24px] font-bold">Keuangan</h1>
		<span class="text-[13px] text-murot-primary">● Merekam</span>
	</div>

	<div class="flex flex-col gap-3.5">
		<div class="grid grid-cols-[1fr_auto] items-start gap-3.5">
			<div class="flex flex-wrap items-center justify-start gap-2">
				{#each pageState.blueprint.periods as period (period)}
					<button
						type="button"
						class="murot-btn {pageState.view.period === period ? 'murot-btn-primary' : 'murot-btn-secondary'}"
						onclick={() => pageState.setPeriod(period)}
					>
						{period}
					</button>
				{/each}
			</div>

			<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<b class="font-bold">Arus uang</b>
				<div class="flex flex-wrap items-center justify-center gap-5">
					<div class="relative h-[180px] w-[180px]">
						<button
							type="button"
							aria-label="Tampilkan pemasukan"
							onclick={() => pageState.setFilter('in')}
							class="absolute inset-0 cursor-pointer border-0 bg-murot-blue p-0 {pageState.view.flowFilter === 'out' ? 'opacity-25' : 'opacity-100'}"
							style="clip-path:{pageState.blueprint.incomeClipPath}"
						></button>
						<button
							type="button"
							aria-label="Tampilkan pengeluaran"
							onclick={() => pageState.setFilter('out')}
							class="absolute inset-0 cursor-pointer border-0 bg-murot-orange p-0 {pageState.view.flowFilter === 'in' ? 'opacity-25' : 'opacity-100'}"
							style="clip-path:{pageState.blueprint.expenseClipPath}"
						></button>
						<button
							type="button"
							aria-label="Tampilkan semua arus uang"
							onclick={() => pageState.setFilter('semua')}
							class="absolute inset-9 flex cursor-pointer flex-col items-center justify-center rounded-full border-0 bg-transparent font-sans"
						>
							<span class="text-[11px] text-murot-muted">Selisih</span>
							<b class="font-bold text-murot-ink">+770rb</b>
						</button>
					</div>

					<div class="flex min-w-0 flex-col gap-0">
						<button
							type="button"
							onclick={() => pageState.setFilter('in')}
							class="flex min-h-[44px] cursor-pointer items-center border-0 bg-transparent p-0 font-sans text-[13px] text-murot-blue {pageState.view.flowFilter === 'in' ? 'font-bold' : 'font-normal'}"
						>
							■ Pemasukan · Rp1.250.000
						</button>
						<button
							type="button"
							onclick={() => pageState.setFilter('out')}
							class="flex min-h-[44px] cursor-pointer items-center border-0 bg-transparent p-0 font-sans text-[13px] text-murot-warn {pageState.view.flowFilter === 'out' ? 'font-bold' : 'font-normal'}"
						>
							■ Pengeluaran · Rp480.000
						</button>
						<button
							type="button"
							onclick={() => pageState.setFilter('semua')}
							class="flex min-h-[44px] cursor-pointer items-center border-0 bg-transparent p-0 font-sans text-[13px] text-murot-ink {pageState.view.flowFilter === 'semua' ? 'font-bold' : 'font-normal'}"
						>
							Tampilkan semua
						</button>
					</div>
				</div>
				<span class="text-[13px] text-murot-muted">
					Ketuk bagian chart untuk menyaring transaksi.
				</span>
			</div>
		</div>

		<input
			aria-label="Cari nama atau nomor"
			placeholder="Cari nama atau nomor"
			class="murot-input"
			bind:value={pageState.view.searchQuery}
		/>

		<div class="grid grid-cols-3 items-stretch gap-3.5">
			{#each pageState.visibleTransactions as tx (tx.id)}
				<div class="flex flex-col gap-2 rounded-[10px] border border-murot-border bg-white p-3">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<b class="text-[13px] font-bold">{tx.name}</b>
						<span
							class="text-[11px] font-bold {tx.type === 'in' ? 'text-murot-blue' : 'text-murot-warn'}"
						>
							{tx.amountLabel}
						</span>
					</div>
					<div class="flex-1 rounded-[10px] bg-murot-wa-bg p-2">
						<div class="w-fit rounded-lg bg-white px-2.5 py-2 text-[13px]">
							{tx.bubbleText}
						</div>
					</div>
					<div class="flex flex-wrap items-center justify-between gap-2">
						<span class="text-[13px] text-murot-muted">{tx.meta}</span>
						<a href="/chat?room={tx.roomId}" class="murot-btn murot-btn-secondary">Lihat di Chat</a>
					</div>
				</div>
			{:else}
				<div class="text-[13px] text-murot-muted">Tidak ada transaksi yang cocok.</div>
			{/each}
		</div>

		<span class="text-[13px] text-murot-muted">
			Pencatatan hanya jalan jika diaktifkan di Pengaturan. Foto dan dokumen juga butuh izin media.
		</span>
	</div>
</div>
