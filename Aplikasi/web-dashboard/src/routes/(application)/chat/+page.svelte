<script lang="ts">
  import type { PageProps } from './$types';
  import { page } from '$app/state';
  import { ChatPageState } from './state.svelte';
  import { MessagesChat, UsersDataState } from '#lib/state/global.svelte.ts';
  import { ModelsEnums } from '#lib/models/enums.ts';
  import { MediaChat } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
  const pageState = new ChatPageState();
  let statusMessage = $state('');
  let editingScheduledId = $state<string | null>(null);

  const entities = $derived(Object.values(UsersDataState.ce ?? {}));
  const scheduledChats = $derived(Object.values(UsersDataState.sc ?? {}));
  const messages = $derived(Object.values(MessagesChat.messages ?? {}));

  function categoryOf(kind: string | null) {
    if (kind === ModelsEnums.KindGroup) return 'Grup';
    if (kind === ModelsEnums.KindCommunity) return 'Komunitas';
    return 'Personal';
  }

  function messagesFor(entity: (typeof entities)[number]) {
    return messages
      .filter(
        (message) =>
          (entity.id !== null && message.chat_entities_id === entity.id) ||
          (entity.wa_jid !== null && message.chat_jid === entity.wa_jid),
      )
      .sort((a, b) => timestamp(a.created_at) - timestamp(b.created_at));
  }

  function timestamp(value: Date | string | null) {
    if (!value) return 0;
    const date = value instanceof Date ? value : new Date(value);
    return Number.isNaN(date.getTime()) ? 0 : date.getTime();
  }

  function latestMessage(entity: (typeof entities)[number]) {
    return messagesFor(entity).at(-1);
  }

  const visibleEntities = $derived.by(() => {
    const query = pageState.view.searchQuery.trim().toLowerCase();
    return entities
      .filter(
        (entity) =>
          pageState.view.activeTab === 'Semua' ||
          categoryOf(entity.kind) === pageState.view.activeTab,
      )
      .filter((entity) => {
        const name = entity.display_name ?? entity.nomor ?? entity.wa_jid ?? '';
        const latest = latestMessage(entity);
        const textMatches =
          !query ||
          `${name} ${latest?.text ?? ''} ${entity.relation ?? ''}`.toLowerCase().includes(query);
        const relationMatches =
          pageState.view.relationFilter === 'SEMUA' ||
          entity.relation === pageState.view.relationFilter;
        const typeMatches =
          pageState.view.chatTypeFilter === 'SEMUA' ||
          latest?.chat_type === pageState.view.chatTypeFilter;
        const urgencyMatches =
          pageState.view.urgencyFilter !== ModelsEnums.Urgent || latest?.urgency === 'HIGH';
        return textMatches && relationMatches && typeMatches && urgencyMatches;
      })
      .sort((a, b) => {
        return (
          timestamp(latestMessage(b)?.created_at ?? null) -
          timestamp(latestMessage(a)?.created_at ?? null)
        );
      });
  });

  const selectedEntity = $derived(
    visibleEntities.find((entity) => entity.id === pageState.view.selectedRoomId) ??
      visibleEntities[0] ??
      null,
  );
  const selectedMessages = $derived(selectedEntity ? messagesFor(selectedEntity) : []);

  $effect(() => {
    const roomParam = page.url.searchParams.get('room');
    if (!roomParam) return;
    const room = entities.find((entity) => entity.id === roomParam || entity.wa_jid === roomParam);
    if (room?.id) pageState.applyRoomFromQuery(room.id);
  });

  function dateLabel(value: Date | string | null) {
    if (!value) return 'Waktu tidak tersedia';
    const date = value instanceof Date ? value : new Date(value);
    return Number.isNaN(date.getTime()) ? 'Waktu tidak tersedia' : date.toLocaleString('id-ID');
  }

  function datetimeLocal(value: Date | string | null) {
    if (!value) return '';
    const date = value instanceof Date ? value : new Date(value);
    return Number.isNaN(date.getTime())
      ? ''
      : new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
  }

  async function submitScheduled() {
    const form = pageState.view.scheduledForm;
    const targetName = form.target.trim().toLowerCase();
    const target = entities.find((entity) =>
      [entity.display_name, entity.nomor, entity.wa_jid].some(
        (value) => value?.toLowerCase() === targetName,
      ),
    );
    const scheduledAt = new Date(form.scheduleLabel);
    if (!target?.wa_jid || !target.kind || !target.id) {
      statusMessage = 'Pilih tujuan yang sudah terdaftar di Relasi.';
      return;
    }
    if (!form.message.trim() || !form.scheduleLabel || Number.isNaN(scheduledAt.getTime())) {
      statusMessage = 'Isi waktu jadwal dan pesan yang valid.';
      return;
    }
    const payload = {
      user_id: UsersDataState.u?.id,
      target_jid: target.wa_jid,
      target_kind: target.kind,
      message_text: form.message.trim(),
      scheduled_at: scheduledAt.toISOString(),
      hari: null,
    };
    const status = editingScheduledId
      ? await UsersDataState.UpdateScheduledChat({ ...payload, id: editingScheduledId })
      : await UsersDataState.CreateScheduledChat(payload);
    if (status === 200 || status === 201) {
      form.target = '';
      form.scheduleLabel = '';
      form.message = '';
      editingScheduledId = null;
      statusMessage = 'Pesan terjadwal berhasil disimpan.';
    } else {
      statusMessage = `Gagal menyimpan pesan terjadwal (${status}).`;
    }
  }

  function editScheduled(item: (typeof scheduledChats)[number]) {
    editingScheduledId = item.id;
    pageState.view.scheduledForm.target =
      item.display_name ?? item.nomor?.toString() ?? item.target_jid ?? '';
    pageState.view.scheduledForm.scheduleLabel = datetimeLocal(item.scheduled_at);
    pageState.view.scheduledForm.message = item.message_text ?? '';
  }

  async function deleteScheduled(id: string | null) {
    if (!id) return;
    const status = await UsersDataState.DeleteScheduledChat({ id });
    statusMessage =
      status === 200 ? 'Pesan terjadwal dihapus.' : `Gagal menghapus pesan terjadwal (${status}).`;
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex min-h-0 min-w-0 flex-1 overflow-hidden">
  <aside
    class="flex w-[340px] flex-none flex-col overflow-auto border-r border-murot-border bg-white"
  >
    <div class="flex flex-col gap-2 px-4 py-3.5">
      <h1 class="m-0 text-[22px] font-bold">Chat</h1>
      <input
        aria-label="Cari chat"
        placeholder="Cari chat"
        class="murot-input"
        bind:value={pageState.view.searchQuery}
      />
      <div class="flex flex-wrap gap-2">
        {#each pageState.blueprint.tabs as tab (tab)}
          <button
            type="button"
            class="murot-btn {pageState.view.activeTab === tab
              ? 'murot-btn-primary'
              : 'murot-btn-secondary'}"
            onclick={() => pageState.setTab(tab)}
          >
            {tab}
          </button>
        {/each}
      </div>
      <button
        type="button"
        class="murot-btn w-full {pageState.view.showScheduled
          ? 'murot-btn-primary'
          : 'murot-btn-secondary'}"
        onclick={() => pageState.openScheduled()}
      >
        Pesan terjadwal · {scheduledChats.length}
      </button>
      <button
        type="button"
        class="cursor-pointer border-0 bg-transparent px-0 py-0.5 text-left font-sans text-[13px] text-murot-muted"
        onclick={() => pageState.toggleFilterBar()}
      >
        Filter relasi, jenis, urgensi ▾
      </button>
      {#if pageState.view.showFilterBar}
        <div class="grid grid-cols-2 gap-1.5">
          <select
            aria-label="Filter relasi"
            class="murot-input min-h-[36px] px-2 text-[12px]"
            bind:value={pageState.view.relationFilter}
          >
            <option value="SEMUA">Semua relasi</option>
            {#each ModelsEnums.RelationLabelValues as relation}
              <option value={relation}>{relation}</option>
            {/each}
          </select>
          <select
            aria-label="Filter jenis"
            class="murot-input min-h-[36px] px-2 text-[12px]"
            bind:value={pageState.view.chatTypeFilter}
          >
            <option value="SEMUA">Semua jenis</option>
            {#each ModelsEnums.ChatTypeValues as chatType}
              <option value={chatType}>{chatType}</option>
            {/each}
          </select>
          <select
            aria-label="Filter urgensi"
            class="murot-input col-span-2 min-h-[36px] px-2 text-[12px]"
            bind:value={pageState.view.urgencyFilter}
          >
            <option value="SEMUA">Semua urgensi</option>
            <option value="URGENT">HIGH</option>
          </select>
        </div>
      {/if}
    </div>

    {#each visibleEntities as entity (entity.id)}
      <button
        type="button"
        class="flex w-full flex-col gap-1.5 border-0 border-b border-murot-surface-muted px-4 py-3 text-left {!pageState
          .view.showScheduled && selectedEntity?.id === entity.id
          ? 'shadow-[inset_3px_0_0_#17694a]'
          : ''}"
        onclick={() => pageState.selectRoom(entity.id ?? '')}
      >
        <span class="flex w-full justify-between gap-2">
          <b class="text-[14px] font-bold">
            {entity.display_name ?? entity.nomor ?? entity.wa_jid ?? 'Tanpa nama'}
          </b>
          <span class="text-[11px] text-murot-muted">{messagesFor(entity).length}</span>
        </span>
        <span class="line-clamp-2 text-[13px] text-murot-ink-bubble">
          {latestMessage(entity)?.text ?? 'Belum ada pesan tersimpan.'}
        </span>
        <span class="text-[11px] font-semibold text-murot-muted">
          {entity.relation ?? 'UNKNOWN'} · {categoryOf(entity.kind)}
        </span>
      </button>
    {:else}
      <div class="px-4 py-5 text-[13px] text-murot-muted">
        Belum ada chat yang sesuai dengan filter.
      </div>
    {/each}
  </aside>

  {#if pageState.view.showScheduled}
    <section class="flex min-w-0 flex-1 flex-col gap-3.5 overflow-auto bg-murot-bg p-4">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h1 class="m-0 text-[22px] font-bold">Pesan terjadwal</h1>
        {#if statusMessage}<p role="status" class="m-0 text-[13px] text-murot-muted">
            {statusMessage}
          </p>{/if}
      </div>
      <div class="grid grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)] items-start gap-3.5">
        <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
          <b>Daftar terjadwal</b>
          {#each scheduledChats as item (item.id)}
            <div class="flex flex-col gap-1.5 border-t border-murot-surface-muted pt-2.5">
              <b class="text-[13px]">
                {item.display_name ?? item.target_jid ?? 'Tujuan tidak diketahui'}
              </b>
              <span class="text-[12px] text-murot-muted">{dateLabel(item.scheduled_at)}</span>
              <span class="text-[13px]">{item.message_text ?? ''}</span>
              <div class="flex gap-2">
                <button
                  type="button"
                  class="murot-btn murot-btn-secondary"
                  onclick={() => editScheduled(item)}
                >
                  Ubah
                </button>
                <button
                  type="button"
                  class="murot-btn murot-btn-secondary"
                  onclick={() => deleteScheduled(item.id)}
                >
                  Hapus
                </button>
              </div>
            </div>
          {:else}
            <span class="text-[13px] text-murot-muted">Belum ada pesan terjadwal.</span>
          {/each}
        </div>
        <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
          <b>{editingScheduledId ? 'Ubah jadwal' : 'Jadwalkan pesan'}</b>
          <input
            list="chat-targets"
            aria-label="Tujuan"
            placeholder="Cari tujuan yang sudah terdaftar"
            class="murot-input"
            bind:value={pageState.view.scheduledForm.target}
          />
          <datalist id="chat-targets">
            {#each entities as entity (entity.id)}
              <option value={entity.display_name ?? entity.nomor ?? entity.wa_jid ?? ''}></option>
            {/each}
          </datalist>
          <input
            type="datetime-local"
            aria-label="Tanggal dan jam"
            class="murot-input"
            bind:value={pageState.view.scheduledForm.scheduleLabel}
          />
          <textarea
            aria-label="Isi pesan"
            placeholder="Isi pesan"
            rows="4"
            class="murot-input resize-y"
            bind:value={pageState.view.scheduledForm.message}></textarea>
          <button type="button" class="murot-btn murot-btn-primary" onclick={submitScheduled}>
            {editingScheduledId ? 'Simpan perubahan' : 'Jadwalkan'}
          </button>
        </div>
      </div>
    </section>
  {:else if selectedEntity}
    <section class="flex min-h-0 min-w-0 flex-1 flex-col bg-murot-wa-bg">
      <header class="border-b border-murot-border bg-white px-3.5 py-2.5">
        <b>
          {selectedEntity.display_name ?? selectedEntity.nomor ?? selectedEntity.wa_jid ?? 'Chat'}
        </b><br />
        <span class="text-[11px] font-semibold text-murot-muted">
          {selectedEntity.relation ?? 'UNKNOWN'} · {categoryOf(selectedEntity.kind)}
        </span>
      </header>
      <div class="flex min-h-0 flex-1 flex-col gap-1.5 overflow-auto p-3.5">
        {#each selectedMessages as message (message.id)}
          {@const media = message.id ? (MediaChat.medias?.[message.id] ?? null) : null}
          <div
            class="max-w-[80%] whitespace-pre-wrap rounded-lg px-2.5 py-2 text-[14px] {message.is_from_me
              ? 'self-end bg-murot-primary-soft'
              : 'self-start bg-white'}"
          >
            {#if message.has_media}
              {#if media?.media_url}
                {#if media.category === 'IMAGES'}
                  <a
                    href={media.media_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    class="mb-1.5 block overflow-hidden rounded-md"
                  >
                    <img
                      src={media.media_url}
                      alt={message.text ?? 'Gambar'}
                      loading="lazy"
                      class="max-h-[320px] w-full rounded-md object-cover"
                    />
                  </a>
                {:else if media.category === 'VIDEO'}
                  <video
                    src={media.media_url}
                    controls
                    preload="metadata"
                    class="mb-1.5 max-h-[320px] w-full rounded-md bg-black"
                  >
                    <track kind="captions" />
                  </video>
                {:else if media.category === 'AUDIO'}
                  <audio
                    src={media.media_url}
                    controls
                    preload="metadata"
                    class="mb-1.5 w-[260px] max-w-full"
                  ></audio>
                {:else if media.category === 'DOCUMENTS'}
                  <a
                    href={media.media_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    class="mb-1.5 flex items-center gap-2 rounded-md border border-murot-border bg-white/70 px-3 py-2 text-[13px] font-medium text-murot-ink-bubble no-underline hover:bg-white"
                  >
                    <span>Dokumen {media.extension ?? ''}</span>
                  </a>
                {:else}
                  <a
                    href={media.media_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    class="mb-1.5 inline-block text-[13px] underline"
                  >
                    Buka media {media.extension ?? ''}
                  </a>
                {/if}
              {:else}
                <div
                  class="mb-1.5 rounded-md border border-dashed border-murot-border px-3 py-2 text-[12px] text-murot-muted"
                >
                  Media belum tersedia
                </div>
              {/if}
            {/if}

            {#if message.text}
              {message.text}
            {:else if !message.has_media}
              Pesan kosong
            {/if}

            <div class="mt-1 text-right text-[11px] text-murot-muted">
              {dateLabel(message.created_at)}
            </div>
          </div>
        {:else}
          <p class="m-0 text-center text-[13px] text-murot-muted">
            Belum ada pesan tersimpan untuk chat ini.
          </p>
        {/each}
      </div>
      <div class="bg-murot-wa-bar p-3.5 text-center">
        <span class="text-[12px] text-murot-ink-muted">
          Chat ditampilkan dari data yang tersimpan. Balasan dilakukan melalui WhatsApp.
        </span>
      </div>
    </section>
  {:else}
    <div
      class="flex flex-1 items-center justify-center bg-murot-wa-bg p-6 text-center text-[13px] text-murot-muted"
    >
      Pilih chat untuk melihat pesan yang tersimpan.
    </div>
  {/if}
</div>
