<script lang="ts">
	import type { PageProps } from './$types';
	import { page } from '$app/state';
	import { ChatPageState } from './+state.svelte';

	let { data }: PageProps = $props();
	const pageState = new ChatPageState();

	$effect(() => {
		const roomParam = page.url.searchParams.get('room');
		if (roomParam) {
			pageState.applyRoomFromQuery(roomParam);
		}
	});
</script>

<svelte:head>
	<title>{data.title}</title>
</svelte:head>

<div class="flex min-h-0 flex-1 overflow-hidden">
	<!-- Left chat list -->
	<aside class="flex w-[340px] flex-none flex-col overflow-auto border-r border-murot-border bg-white">
		<div class="flex flex-col gap-2 px-4 py-3.5">
			<h1 class="m-0 text-[22px] font-bold">Chat</h1>
			<input
				aria-label="Cari chat"
				placeholder="Cari chat"
				class="murot-input"
				bind:value={pageState.view.searchQuery}
			/>
			<div class="flex flex-wrap items-center justify-start gap-2">
				{#each pageState.blueprint.tabs as tab (tab)}
					<button
						type="button"
						class="murot-btn {pageState.view.activeTab === tab ? 'murot-btn-primary' : 'murot-btn-secondary'}"
						onclick={() => pageState.setTab(tab)}
					>
						{tab}
					</button>
				{/each}
			</div>

			<div class="flex flex-col gap-1.5">
				<span class="text-[12px] text-murot-muted">Skor kepentingan</span>
				<div class="flex gap-[3px]">
					{#each pageState.blueprint.scoreLegend as item (item.score)}
						<span
							class="flex-1 rounded-[6px] py-[5px] text-center text-[11px] font-bold"
							style="background:{item.bg};color:{item.color}"
						>
							{item.score}
						</span>
					{/each}
				</div>
			</div>

			<button
				type="button"
				class="murot-btn w-full gap-1.5 {pageState.view.showScheduled ? 'murot-btn-primary' : 'murot-btn-secondary'}"
				onclick={() => pageState.openScheduled()}
			>
				⏱ Pesan terjadwal · {pageState.scheduled.length}
			</button>

			<button
				type="button"
				onclick={() => pageState.toggleFilterBar()}
				class="cursor-pointer border-0 bg-transparent px-0 py-0.5 text-left font-sans text-[13px] text-murot-muted"
			>
				Filter: Relasi ▾ · Jenis ▾ · Urgensi ▾ · Waktu ▾
			</button>

			{#if pageState.view.showFilterBar}
				<div class="grid grid-cols-2 gap-1.5 pt-1">
					<select
						aria-label="Filter relasi"
						class="murot-input min-h-[36px] px-2 text-[12px]"
						bind:value={pageState.view.relationFilter}
					>
						<option value="SEMUA">Semua Relasi</option>
						<option value="FAMILY">FAMILY</option>
						<option value="PARTNER">PARTNER</option>
						<option value="FRIEND">FRIEND</option>
						<option value="PRODUCTIVE">PRODUCTIVE</option>
						<option value="TRANSACTIONAL">TRANSACTIONAL</option>
						<option value="UNKNOWN">UNKNOWN</option>
					</select>
					<select
						aria-label="Filter jenis"
						class="murot-input min-h-[36px] px-2 text-[12px]"
						bind:value={pageState.view.chatTypeFilter}
					>
						<option value="SEMUA">Semua Jenis</option>
						<option value="ANCAMAN">ANCAMAN</option>
						<option value="CURHAT">CURHAT</option>
						<option value="TRANSAKSIONAL">TRANSAKSIONAL</option>
						<option value="BIASA">BIASA</option>
						<option value="SPAM">SPAM</option>
					</select>
					<select
						aria-label="Filter urgensi"
						class="murot-input col-span-2 min-h-[36px] px-2 text-[12px]"
						bind:value={pageState.view.urgencyFilter}
					>
						<option value="SEMUA">Semua Urgensi</option>
						<option value="URGENT">Hanya URGENT</option>
					</select>
				</div>
			{/if}
		</div>

		{#each pageState.visibleRooms as room (room.id)}
			{@const meta = room.listMeta!}
			<button
				type="button"
				onclick={() => pageState.selectRoom(room.id)}
				class="flex w-full cursor-pointer flex-col gap-1.5 border-0 border-b border-murot-surface-muted px-4 py-3 text-left font-sans {!pageState.view.showScheduled && pageState.view.selectedRoomId === room.id ? 'shadow-[inset_3px_0_0_#17694a]' : ''}"
				style="background:{meta.bg}"
			>
				<span class="flex w-full items-center justify-between gap-2">
					<b class="text-[14px] font-bold text-murot-ink">{meta.name}</b>
					<span
						class="box-border min-w-[34px] flex-none rounded-full px-1.5 py-1 text-center text-[12px] font-bold"
						style="background:{meta.badgeBg};color:{meta.badgeColor}"
					>
						{meta.badge}
					</span>
				</span>
				<span class="text-[13px] text-murot-ink-bubble">{meta.preview}</span>
				<span class="text-[11px] font-semibold" style="color:{meta.metaColor}">{meta.meta}</span>
			</button>
		{:else}
			<div class="px-4 py-5 text-[13px] text-murot-muted">
				Tidak ada chat yang cocok dengan filter.
			</div>
		{/each}
	</aside>

	<!-- Right panel: active room OR scheduled messages -->
	{#if pageState.view.showScheduled}
		<div class="flex min-w-0 flex-1 flex-col overflow-auto bg-murot-bg">
			<div class="flex flex-col gap-3.5 p-4">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<h1 class="m-0 text-[22px] font-bold">Pesan terjadwal</h1>
					<span class="text-[13px] text-murot-muted">
						Pesan dikirim otomatis pada waktu yang kamu tentukan.
					</span>
				</div>

				<div class="grid grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)] items-start gap-3.5">
					<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<b class="font-bold">Daftar terjadwal</b>
							<span class="text-[12px] text-murot-muted">scheduled_chats</span>
						</div>

						{#each pageState.scheduled as item (item.id)}
							<div class="flex flex-col gap-1.5 border-t border-murot-surface-muted pt-2.5">
								<div class="flex items-center justify-between gap-2">
									<b class="text-[13px] font-bold">{item.target}</b>
									<span
										class="text-[11px] font-bold"
										style="color:{pageState.blueprint.statusColor(item.status)}"
									>
										{item.status}
									</span>
								</div>
								<span class="text-[13px] text-murot-muted">{item.scheduleLabel}</span>
								<span class="text-[13px]">{item.message}</span>
								<div class="flex flex-wrap gap-2">
									{#if item.status === 'MENUNGGU'}
										<button
											type="button"
											class="murot-btn murot-btn-secondary"
											onclick={() => pageState.editScheduled(item)}
										>
											Ubah
										</button>
										<button
											type="button"
											class="murot-btn murot-btn-secondary"
											onclick={() => pageState.cancelScheduled(item.id)}
										>
											Batalkan
										</button>
									{:else if item.status === 'GAGAL'}
										<button
											type="button"
											class="murot-btn murot-btn-secondary"
											onclick={() => pageState.resendScheduled(item)}
										>
											Kirim ulang
										</button>
										<button
											type="button"
											class="murot-btn murot-btn-secondary"
											onclick={() => pageState.deleteScheduled(item.id)}
										>
											Hapus
										</button>
									{:else}
										<button
											type="button"
											class="murot-btn murot-btn-secondary"
											onclick={() => pageState.deleteScheduled(item.id)}
										>
											Hapus
										</button>
									{/if}
								</div>
							</div>
						{:else}
							<span class="border-t border-murot-surface-muted pt-2.5 text-[13px] text-murot-muted">
								Belum ada pesan terjadwal.
							</span>
						{/each}
					</div>

					<div class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
						<b class="font-bold">Jadwalkan pesan baru</b>
						<div class="flex flex-wrap items-center justify-start gap-2">
							{#each pageState.blueprint.scheduledCategories as cat (cat)}
								<button
									type="button"
									class="murot-btn {pageState.view.scheduledForm.category === cat ? 'murot-btn-primary' : 'murot-btn-secondary'}"
									onclick={() => pageState.setScheduledCategory(cat)}
								>
									{cat}
								</button>
							{/each}
						</div>
						<input
							aria-label="Tujuan"
							placeholder="Tujuan"
							class="murot-input"
							bind:value={pageState.view.scheduledForm.target}
						/>
						<input
							aria-label="Tanggal dan jam"
							placeholder="Tanggal dan jam"
							class="murot-input"
							bind:value={pageState.view.scheduledForm.scheduleLabel}
						/>
						<textarea
							aria-label="Isi pesan"
							placeholder="Isi pesan"
							rows="4"
							class="box-border w-full resize-y rounded-[10px] border border-murot-border p-2.5 font-sans text-[13px] leading-[1.5]"
							bind:value={pageState.view.scheduledForm.message}
						></textarea>
						<button
							type="button"
							class="murot-btn murot-btn-primary"
							onclick={() => pageState.submitScheduled()}
						>
							Jadwalkan
						</button>
					</div>
				</div>
			</div>
		</div>
	{:else}
		{@const room = pageState.activeRoom}
		<div class="flex min-h-0 min-w-0 flex-1 flex-col bg-murot-wa-bg">
			<div class="flex items-center gap-2 border-b border-murot-border bg-white px-3.5 py-2.5">
				<div class="min-w-0 flex-1">
					<b class="font-bold">{room.name}</b><br />
					<span class="text-[11px] font-semibold text-murot-muted">{room.subtitle}</span>
				</div>
				<span
					class="box-border min-w-[34px] flex-none rounded-full px-1.5 py-1 text-center text-[12px] font-bold"
					style="background:{room.badgeBg};color:{room.badgeColor}"
				>
					{room.badge}
				</span>
			</div>

			{#if room.num === 1}
				<div class="flex min-h-0 flex-1 flex-col-reverse overflow-auto">
					<div class="flex flex-col gap-1.5 p-3.5">
						{#each room.messages as msg, idx (idx)}
							<div
								class="max-w-[80%] rounded-lg px-2.5 py-2 text-[14px] {msg.fromMe ? 'self-end' : 'self-start'}"
								style="background:{msg.bg}{msg.border ? `;border:${msg.border}` : ''}"
							>
								{msg.text}
								{#if msg.metaLeft}
									<div
										class="mt-1 flex justify-between gap-3.5 text-[11px] text-murot-green-dark"
										style={msg.metaColor ? `color:${msg.metaColor}` : undefined}
									>
										<span>{msg.metaLeft}</span>
										<b class="font-bold">{msg.metaRight}</b>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				</div>
			{:else}
				<div class="flex min-h-0 flex-1 flex-col justify-end gap-1.5 overflow-auto p-3.5">
					{#each room.messages as msg, idx (idx)}
						<div
							class="max-w-[80%] rounded-lg px-2.5 py-2 text-[14px] {msg.fromMe ? 'self-end' : 'self-start'}"
							style="background:{msg.bg}{msg.border ? `;border:${msg.border}` : ''}"
						>
							{msg.text}
						</div>
					{/each}
				</div>
			{/if}

			<div class="bg-murot-wa-bar p-3.5 text-center">
				<span class="text-[12px] text-murot-ink-muted">
					Hanya baca. Balas lewat WhatsApp atau Asisten.
				</span>
			</div>
		</div>
	{/if}
</div>
