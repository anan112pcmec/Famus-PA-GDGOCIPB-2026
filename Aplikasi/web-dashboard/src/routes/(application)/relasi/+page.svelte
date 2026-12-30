<script lang="ts">
	import type { PageProps } from './$types';
	import type { RelationLabel } from './blueprint';
	import { RelasiPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new RelasiPageState();
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h1 class="m-0 text-[24px] font-bold">Relasi</h1>
		<span class="text-[13px] text-murot-primary">● Merekam</span>
	</div>

	<div class="flex min-w-0 flex-col gap-2.5">
		<div class="flex flex-wrap items-center justify-start gap-2">
			{#each pageState.blueprint.categories as cat (cat)}
				<button
					type="button"
					class="murot-btn {pageState.view.activeCategory === cat ? 'murot-btn-primary' : 'murot-btn-secondary'}"
					onclick={() => pageState.setCategory(cat)}
				>
					{cat}
				</button>
			{/each}
		</div>

		<input
			aria-label="Cari nama atau nomor"
			placeholder="Cari nama atau nomor"
			class="murot-input"
			bind:value={pageState.view.searchQuery}
		/>

		<div class="flex flex-wrap items-center justify-start gap-2">
			<button
				type="button"
				class="murot-btn {pageState.view.sort === 'aktif' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
				onclick={() => pageState.setSort('aktif')}
			>
				Paling aktif
			</button>
			<button
				type="button"
				class="murot-btn {pageState.view.sort === 'tidak_aktif' ? 'murot-btn-primary' : 'murot-btn-secondary'}"
				onclick={() => pageState.setSort('tidak_aktif')}
			>
				Paling tidak aktif
			</button>
		</div>

		<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
			<b class="font-bold">Label otomatis oleh AI, bisa diubah</b>

			{#each pageState.visibleEntries as entry, i (entry.id)}
				<div class="flex flex-nowrap items-center justify-between gap-2 border-t border-murot-surface-muted pt-2">
					<div class="flex min-w-0 flex-1 flex-col gap-0.5">
						<b class="text-[13px] font-bold">{i + 1}. {entry.name}</b>
						<span class="text-[13px] text-murot-muted">{entry.messageCount} pesan</span>
					</div>
					<div class="flex flex-nowrap items-center gap-2">
						<select
							aria-label="Relasi"
							value={entry.label}
							onchange={(e) =>
								pageState.updateLabel(entry, (e.currentTarget as HTMLSelectElement).value as RelationLabel)}
							class="min-h-[44px] rounded-[10px] border border-murot-border bg-white px-2 font-sans text-[13px] text-murot-ink"
						>
							{#each pageState.blueprint.labels as lbl (lbl)}
								<option value={lbl}>{lbl}</option>
							{/each}
						</select>
						<button
							type="button"
							class="murot-btn {entry.monitored ? 'murot-btn-primary' : 'murot-btn-secondary'}"
							onclick={() => pageState.toggleMonitored(entry)}
						>
							{entry.monitored ? 'Diawasi' : 'Dikecualikan'}
						</button>
					</div>
				</div>
			{:else}
				<span class="border-t border-murot-surface-muted pt-2 text-[13px] text-murot-muted">
					Tidak ada ruang yang cocok.
				</span>
			{/each}
		</div>

		<span class="text-[13px] text-murot-muted">
			Ruang yang dikecualikan tidak dipantau, diringkas, atau disimpan.
		</span>
	</div>
</div>
