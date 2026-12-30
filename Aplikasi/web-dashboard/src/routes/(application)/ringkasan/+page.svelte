<script lang="ts">
	import type { PageProps } from './$types';
	import { RingkasanPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new RingkasanPageState();
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-4 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h1 class="m-0 text-[24px] font-bold">Ringkasan</h1>
		<span class="text-[13px] text-murot-primary">● Merekam</span>
	</div>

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
		<button
			type="button"
			class="murot-btn murot-btn-secondary"
			onclick={() => pageState.openDisplaySettings()}
		>
			Atur tampilan
		</button>
	</div>

	<section class="relative flex min-w-0 flex-col gap-2.5">
		<div class="flex flex-wrap items-center justify-between gap-2.5">
			<div>
				<h2 class="m-0 text-[16px] font-bold">Chat penting</h2>
				<span class="text-[12px] text-murot-muted">Geser ke samping untuk lihat lainnya</span>
			</div>
			<div class="flex flex-wrap gap-1.5">
				<button
					type="button"
					class="murot-btn {pageState.view.sort === 'skor' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
					onclick={() => pageState.setSort('skor')}
				>
					Skor tertinggi
				</button>
				<button
					type="button"
					class="murot-btn {pageState.view.sort === 'terbaru' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
					onclick={() => pageState.setSort('terbaru')}
				>
					Terbaru
				</button>
				<button
					type="button"
					class="murot-btn {pageState.view.sort === 'urgent' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
					onclick={() => pageState.setSort('urgent')}
				>
					Urgent dulu
				</button>
			</div>
		</div>

		<div class="murot-strip flex snap-x snap-proximity gap-3 overflow-x-auto pb-2.5">
			{#each pageState.sortedCards as card (card.id)}
				<a
					href="/chat?room={card.roomId}"
					class="box-border flex w-[240px] flex-none snap-start flex-col gap-2 rounded-xl border p-3 text-murot-ink no-underline hover:text-murot-ink"
					style="border-color:{card.borderColor};background:{card.cardBg}"
				>
					<span class="flex items-center justify-between gap-2">
						<b class="text-[14px] font-bold">{card.name}</b>
						<span
							class="box-border min-w-[34px] flex-none rounded-full px-1.5 py-1 text-center text-[12px] font-bold"
							style="background:{card.badgeBg};color:{card.badgeColor}"
						>
							{card.count}
						</span>
					</span>
					<span class="line-clamp-3 flex-1 text-[13px] leading-[1.45]">
						{card.message}
					</span>
					<span
						class="flex items-center justify-between gap-2 text-[11px] font-semibold"
						style="color:{card.metaColor}"
					>
						<span>{card.meta}</span>
						{#if card.urgent}
							<span class="text-[11px] font-bold text-murot-urgent">URGENT</span>
						{/if}
					</span>
					<span class="text-[11px] text-murot-muted">{card.timeLabel}</span>
				</a>
			{/each}
		</div>
	</section>

	<div class="grid grid-cols-[1.5fr_1fr_1fr] items-stretch gap-3.5">
		<section class="box-border flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5">
			<div>
				<h2 class="m-0 text-[14px] font-bold">Rangkuman AI hari ini</h2>
				<span class="text-[12px] text-murot-muted">Ditulis dari 128 pesan</span>
			</div>
			<p class="m-0 text-[13px] leading-[1.6]">
				Hari ini cukup ramai di siang hari, sebagian besar obrolan ringan. Yang perlu didahulukan:
				jemput Ibu jam 5 dan revisi Proyek KP sebelum Jumat. Ada 1 nomor tak dikenal yang minta kode
				OTP, jangan dibalas. Dari keuangan, ada pemasukan Rp350.000 dan pengeluaran Rp180.000.
			</p>
		</section>

		<section class="box-border flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5">
			<div>
				<h2 class="m-0 text-[14px] font-bold">Paling aktif hari ini</h2>
				<span class="text-[12px] text-murot-muted">Kontak, grup, komunitas</span>
			</div>
			{#each pageState.blueprint.mostActiveRows as row (row.label)}
				<div class="flex justify-between gap-2 border-t border-murot-surface-muted pt-2 text-[13px]">
					<span class="text-murot-muted">{row.label}</span>
					<b class="text-right font-bold text-murot-ink">{row.value}</b>
				</div>
			{/each}
		</section>

		<section class="box-border flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5">
			<div>
				<h2 class="m-0 text-[14px] font-bold">Aktivitas asisten hari ini</h2>
				<span class="text-[12px] text-murot-muted">Idle persona dan pesan terjadwal</span>
			</div>
			{#each pageState.blueprint.assistantActivityRows as row (row.label)}
				<div class="flex justify-between gap-2 border-t border-murot-surface-muted pt-2 text-[13px]">
					<span class="text-murot-muted">{row.label}</span>
					<b class="text-right font-bold text-murot-ink">{row.value}</b>
				</div>
			{/each}
		</section>
	</div>

	<div class="grid grid-cols-5 items-stretch gap-3.5">
		{#each pageState.blueprint.kpiCards as kpi (kpi.label)}
			<div class="box-border flex min-w-0 flex-col gap-1.5 rounded-[10px] border border-murot-border bg-white p-3.5">
				<span class="text-[13px] text-murot-muted">{kpi.label}</span>
				<b class="text-[24px] font-bold text-murot-ink" style={kpi.valueColor ? `color:${kpi.valueColor}` : undefined}>{kpi.value}</b>
			</div>
		{/each}
	</div>

	<div class="grid grid-cols-3 items-stretch gap-3.5">
		<section class="box-border flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5">
			<div>
				<h2 class="m-0 text-[14px] font-bold">Jenis obrolan hari ini</h2>
				<span class="text-[12px] text-murot-muted">128 pesan · data contoh</span>
			</div>
			{#each pageState.blueprint.chatTypeBars as bar (bar.label)}
				<div class="flex flex-col gap-1">
					<div class="flex justify-between text-[12px]">
						<span>{bar.label}</span>
						<b class="font-bold">{bar.count}</b>
					</div>
					<div class="h-2 rounded bg-murot-surface-muted">
						<div class="h-2 rounded" style="width:{bar.percent}%;background:{bar.color}"></div>
					</div>
				</div>
			{/each}
		</section>

		<section class="box-border flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5">
			<div>
				<h2 class="m-0 text-[14px] font-bold">Pesan per relasi</h2>
				<span class="text-[12px] text-murot-muted">Dari siapa chat hari ini datang</span>
			</div>
			{#each pageState.blueprint.relationBars as bar (bar.label)}
				<div class="flex flex-col gap-1">
					<div class="flex justify-between text-[12px]">
						<span>{bar.label}</span>
						<b class="font-bold">{bar.count}</b>
					</div>
					<div class="h-2 rounded bg-murot-surface-muted">
						<div class="h-2 rounded" style="width:{bar.percent}%;background:{bar.color}"></div>
					</div>
				</div>
			{/each}
		</section>

		<div class="flex min-w-0 flex-col gap-3.5">
			<section class="box-border flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5">
				<div>
					<h2 class="m-0 text-[14px] font-bold">Obrolan transaksi hari ini</h2>
					<span class="text-[12px] text-murot-muted">17 pesan dari 5 chat</span>
				</div>
				{#each pageState.blueprint.transactionRows as row (row.label)}
					<div class="flex justify-between gap-2 border-t border-murot-surface-muted pt-2 text-[13px]">
						<span class="text-murot-muted">{row.label}</span>
						<b class="text-right font-bold text-murot-ink" style={row.valueColor ? `color:${row.valueColor}` : undefined}>{row.value}</b>
					</div>
				{/each}
			</section>

			<section class="box-border flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5">
				<div>
					<h2 class="m-0 text-[14px] font-bold">Obrolan ancaman hari ini</h2>
					<span class="text-[12px] text-murot-muted">1 ancaman · 4 spam</span>
				</div>
				{#each pageState.blueprint.threatRows as row (row.label)}
					<div class="flex justify-between gap-2 border-t border-murot-surface-muted pt-2 text-[13px]">
						<span class="text-murot-muted">{row.label}</span>
						<b class="text-right font-bold text-murot-ink" style={row.valueColor ? `color:${row.valueColor}` : undefined}>{row.value}</b>
					</div>
				{/each}
			</section>
		</div>
	</div>
</div>
