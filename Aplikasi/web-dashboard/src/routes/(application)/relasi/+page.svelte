<script lang="ts">
  import type { PageProps } from './$types';
  import type { RelasiCategory, RelationLabel } from './blueprint';
  import { RelasiPageState } from './state.svelte';
  import { MessagesChat, UsersDataState } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
  const pageState = new RelasiPageState();
  let statusMessage = $state('');

  function categoryOf(kind: string | null): RelasiCategory {
    const normalized = kind?.toUpperCase();
    if (normalized === 'GROUP') return 'Grup';
    if (normalized === 'COMMUNITY') return 'Komunitas';
    return 'Kontak';
  }

  function messageCount(entityId: string | null) {
    return Object.values(MessagesChat.messages ?? {}).filter(
      (message) => message.chat_entities_id === entityId,
    ).length;
  }

  const visibleEntities = $derived.by(() => {
    const query = pageState.view.searchQuery.trim().toLowerCase();
    return Object.values(UsersDataState.ce ?? {})
      .filter((entity) => categoryOf(entity.kind) === pageState.view.activeCategory)
      .filter((entity) => {
        const name = entity.display_name ?? entity.nomor ?? entity.wa_jid ?? 'Tanpa nama';
        return !query || name.toLowerCase().includes(query);
      })
      .sort((a, b) => {
        const difference = messageCount(a.id) - messageCount(b.id);
        return pageState.view.sort === 'aktif' ? -difference : difference;
      });
  });

  async function updateLabel(id: string | null, label: RelationLabel) {
    const status = await UsersDataState.UpdateChatEntities({
      id,
      relation: label,
    });
    statusMessage = status === 200 ? '' : `Gagal memperbarui label relasi (${status}).`;
  }

  async function toggleMonitored(entity: (typeof visibleEntities)[number]) {
    const monitored = entity.awasi === false;
    const status = await UsersDataState.UpdateChatEntities({
      id: entity.id,
      awasi: monitored,
    });
    if (status !== 200) {
      statusMessage = `Gagal memperbarui pengawasan relasi (${status}).`;
      return;
    }

    const relation = entity.relation ?? 'UNKNOWN';
    const exclusionStatus = monitored
      ? await UsersDataState.DeletePrivacyRelationExclusion({
          user_id: UsersDataState.u?.id,
          relation,
        })
      : await UsersDataState.CreatePrivacyRelationExclusion({
          user_id: UsersDataState.u?.id,
          relation,
        });
    statusMessage =
      exclusionStatus === 200 || exclusionStatus === 201
        ? ''
        : `Pengawasan tersimpan, tetapi pengecualian privasi gagal (${exclusionStatus}).`;
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="m-0 text-[24px] font-bold">Relasi</h1>
    <span class="text-[13px] text-murot-muted">
      ● Mode {UsersDataState.us?.monitoring_type ?? 'tidak tersedia'}
    </span>
  </div>

  <div class="flex min-w-0 flex-col gap-2.5">
    <div class="flex flex-wrap items-center justify-start gap-2">
      {#each pageState.blueprint.categories as cat (cat)}
        <button
          type="button"
          class="murot-btn {pageState.view.activeCategory === cat
            ? 'murot-btn-primary'
            : 'murot-btn-secondary'}"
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
        class="murot-btn {pageState.view.sort === 'aktif'
          ? 'murot-btn-primary'
          : 'murot-btn-secondary'}"
        onclick={() => pageState.setSort('aktif')}
      >
        Paling aktif
      </button>
      <button
        type="button"
        class="murot-btn {pageState.view.sort === 'tidak_aktif'
          ? 'murot-btn-primary'
          : 'murot-btn-secondary'}"
        onclick={() => pageState.setSort('tidak_aktif')}
      >
        Paling tidak aktif
      </button>
    </div>

    <div
      class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <b class="font-bold">Label otomatis oleh AI, bisa diubah</b>

      {#if statusMessage}
        <p role="status" class="m-0 text-[13px] text-murot-danger">{statusMessage}</p>
      {/if}

      {#each visibleEntities as entity, i (entity.id)}
        <div
          class="flex flex-nowrap items-center justify-between gap-2 border-t border-murot-surface-muted pt-2"
        >
          <div class="flex min-w-0 flex-1 flex-col gap-0.5">
            <b class="text-[13px] font-bold">
              {i + 1}. {entity.display_name ?? entity.nomor ?? entity.wa_jid ?? 'Tanpa nama'}
            </b>
            <span class="text-[13px] text-murot-muted">
              {messageCount(entity.id)} pesan · {categoryOf(entity.kind)}
            </span>
          </div>
          <div class="flex flex-nowrap items-center gap-2">
            <select
              aria-label="Relasi"
              value={pageState.blueprint.labels.includes(entity.relation as RelationLabel)
                ? entity.relation
                : 'UNKNOWN'}
              onchange={(e) =>
                updateLabel(
                  entity.id,
                  (e.currentTarget as HTMLSelectElement).value as RelationLabel,
                )}
              class="min-h-[44px] rounded-[10px] border border-murot-border bg-white px-2 font-sans text-[13px] text-murot-ink"
            >
              {#each pageState.blueprint.labels as lbl (lbl)}
                <option value={lbl}>{lbl}</option>
              {/each}
            </select>
            <button
              type="button"
              class="murot-btn {entity.awasi !== false
                ? 'murot-btn-primary'
                : 'murot-btn-secondary'}"
              onclick={() => toggleMonitored(entity)}
            >
              {entity.awasi !== false ? 'Diawasi' : 'Dikecualikan'}
            </button>
          </div>
        </div>
      {:else}
        <span class="border-t border-murot-surface-muted pt-2 text-[13px] text-murot-muted">
          Tidak ada data relasi yang cocok.
        </span>
      {/each}
    </div>

    <span class="text-[13px] text-murot-muted">
      Ruang yang dikecualikan tidak dipantau, diringkas, atau disimpan.
    </span>
  </div>
</div>
