<script lang="ts">
  import type { PageProps } from './$types';
  import { UsersDataState } from '#lib/state/global.svelte.ts';
  import { ModelsEnums } from '#lib/models/enums.ts';
  import { AsistenPageState } from './state.svelte';

  let { data }: PageProps = $props();
  const pageState = new AsistenPageState();

  let autoReplyEnabled = $state(UsersDataState.us?.auto_reply_enabled === true);
  let replyWhenOnline = $state(UsersDataState.us?.reply_when_online === true);
  let persona = $state(UsersDataState.us?.idle_persona_description ?? '');
  let style = $state(UsersDataState.us?.idle_persona_style ?? '');
  let boundaries = $state(UsersDataState.us?.idle_persona_boundaries ?? '');
  let statusMessage = $state('');

  let modelStatusMessage = $state('');
  let modelStatusIsError = $state(false);

  const ump = UsersDataState.ump;
  if (ump !== null) {
    if (ump.text_analyze) {
      pageState.view.userModelPreferences.text_analyze = ump.text_analyze as ModelsEnums.Model;
    }
    if (ump.media_analyze) {
      pageState.view.userModelPreferences.media_analyze = ump.media_analyze as ModelsEnums.Model;
    }
    if (ump.summarize_analyze) {
      pageState.view.userModelPreferences.summarize_analyze =
        ump.summarize_analyze as ModelsEnums.Model;
    }
    if (ump.respond_chat) {
      pageState.view.userModelPreferences.respond_chat = ump.respond_chat as ModelsEnums.Model;
    }
    if (ump.contact_analyze) {
      pageState.view.userModelPreferences.contact_analyze =
        ump.contact_analyze as ModelsEnums.Model;
    }
  }

  async function saveSettings() {
    const status = await UsersDataState.UpdateUserSettings({
      user_id: UsersDataState.u?.id,
      auto_reply_enabled: autoReplyEnabled,
      reply_when_online: replyWhenOnline,
      idle_persona_description: persona || null,
      idle_persona_style: style || null,
      idle_persona_boundaries: boundaries || null,
    });
    statusMessage =
      status === 200
        ? 'Pengaturan asisten berhasil disimpan.'
        : `Gagal menyimpan pengaturan (${status}).`;
  }

  async function saveModelPreferences() {
    const userId = UsersDataState.u?.id;
    if (!userId) {
      modelStatusIsError = true;
      modelStatusMessage = 'User belum login.';
      return;
    }

    const payload = {
      user_id: userId,
      text_analyze: pageState.view.userModelPreferences.text_analyze,
      media_analyze: pageState.view.userModelPreferences.media_analyze,
      summarize_analyze: pageState.view.userModelPreferences.summarize_analyze,
      respond_chat: pageState.view.userModelPreferences.respond_chat,
      contact_analyze: pageState.view.userModelPreferences.contact_analyze,
    };

    const status =
      UsersDataState.ump !== null
        ? await UsersDataState.UpdateUserModelPreference(payload)
        : await UsersDataState.CreateUserModelPreference(payload);

    if (status === 200 || status === 201) {
      modelStatusIsError = false;
      modelStatusMessage = 'Preferensi model berhasil disimpan.';
    } else {
      modelStatusIsError = true;
      modelStatusMessage = `Gagal menyimpan preferensi model (${status}).`;
    }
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

  <div class="grid grid-cols-[1.3fr_1fr] items-start gap-3.5 p-4">
    <section class="flex min-w-0 flex-col gap-3.5">
      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <h2 class="m-0 text-[16px] font-bold">Percakapan AI</h2>
        <p class="m-0 text-[13px] text-murot-muted">
          Belum ada riwayat percakapan AI yang tersimpan di backend. Data contoh tidak ditampilkan.
        </p>
        <a href="/chat-ai" class="murot-btn murot-btn-secondary self-start">Buka Chat AI</a>
      </div>

      <div class="flex flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5">
        <div class="flex flex-col gap-1">
          <h2 class="m-0 text-[16px] font-bold">Preferensi Model AI</h2>
          <p class="m-0 text-[13px] text-murot-muted">
            Pilih model untuk setiap tugas analisis AI.
          </p>
        </div>

        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
          <label class="flex flex-col gap-1 text-[12px] font-medium text-murot-ink">
            Analisis Teks
            <select
              class="box-border w-full rounded-lg border border-murot-border bg-white px-3 py-2 text-[13px] font-normal text-murot-ink outline-none focus:border-murot-primary"
              bind:value={pageState.view.userModelPreferences.text_analyze}
            >
              {#each ModelsEnums.ModelValues as model (model)}
                <option value={model}>{model}</option>
              {/each}
            </select>
          </label>

          <label class="flex flex-col gap-1 text-[12px] font-medium text-murot-ink">
            Analisis Media
            <select
              class="box-border w-full rounded-lg border border-murot-border bg-white px-3 py-2 text-[13px] font-normal text-murot-ink outline-none focus:border-murot-primary"
              bind:value={pageState.view.userModelPreferences.media_analyze}
            >
              {#each ModelsEnums.ModelValues as model (model)}
                <option value={model}>{model}</option>
              {/each}
            </select>
          </label>

          <label class="flex flex-col gap-1 text-[12px] font-medium text-murot-ink">
            Ringkasan
            <select
              class="box-border w-full rounded-lg border border-murot-border bg-white px-3 py-2 text-[13px] font-normal text-murot-ink outline-none focus:border-murot-primary"
              bind:value={pageState.view.userModelPreferences.summarize_analyze}
            >
              {#each ModelsEnums.ModelValues as model (model)}
                <option value={model}>{model}</option>
              {/each}
            </select>
          </label>

          <label class="flex flex-col gap-1 text-[12px] font-medium text-murot-ink">
            Balas Chat
            <select
              class="box-border w-full rounded-lg border border-murot-border bg-white px-3 py-2 text-[13px] font-normal text-murot-ink outline-none focus:border-murot-primary"
              bind:value={pageState.view.userModelPreferences.respond_chat}
            >
              {#each ModelsEnums.ModelValues as model (model)}
                <option value={model}>{model}</option>
              {/each}
            </select>
          </label>

          <label class="flex flex-col gap-1 text-[12px] font-medium text-murot-ink sm:col-span-2">
            Analisis Kontak
            <select
              class="box-border w-full rounded-lg border border-murot-border bg-white px-3 py-2 text-[13px] font-normal text-murot-ink outline-none focus:border-murot-primary"
              bind:value={pageState.view.userModelPreferences.contact_analyze}
            >
              {#each ModelsEnums.ModelValues as model (model)}
                <option value={model}>{model}</option>
              {/each}
            </select>
          </label>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
          <div>
            {#if modelStatusMessage}
              <span
                role="status"
                class="text-[12px] {modelStatusIsError ? 'text-red-600' : 'text-murot-primary'}"
              >
                {modelStatusMessage}
              </span>
            {/if}
          </div>
          <button type="button" class="murot-btn murot-btn-primary" onclick={saveModelPreferences}>
            Simpan model
          </button>
        </div>
      </div>
    </section>

    <section
      class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <h2 class="m-0 text-[16px] font-bold">Persona &amp; balasan</h2>
      <label class="flex items-center justify-between gap-2 text-[13px]">
        <span>Balas otomatis saat tidak aktif</span>
        <input
          type="checkbox"
          aria-label="Balas otomatis saat tidak aktif"
          bind:checked={autoReplyEnabled}
        />
      </label>
      <label class="flex items-center justify-between gap-2 text-[13px]">
        <span>Boleh balas saat saya online</span>
        <input
          type="checkbox"
          aria-label="Boleh balas saat saya online"
          bind:checked={replyWhenOnline}
        />
      </label>
      <label class="flex flex-col gap-1 text-[13px] font-semibold">
        Persona
        <textarea
          aria-label="Persona"
          class="murot-input min-h-24 resize-y font-normal"
          bind:value={persona}></textarea>
      </label>
      <label class="flex flex-col gap-1 text-[13px] font-semibold">
        Gaya bahasa
        <textarea
          aria-label="Gaya bahasa"
          class="murot-input min-h-20 resize-y font-normal"
          bind:value={style}></textarea>
      </label>
      <label class="flex flex-col gap-1 text-[13px] font-semibold">
        Batasan balasan
        <textarea
          aria-label="Batasan balasan"
          class="murot-input min-h-20 resize-y font-normal"
          bind:value={boundaries}></textarea>
      </label>
      {#if statusMessage}<p role="status" class="m-0 text-[13px] text-murot-muted">
          {statusMessage}
        </p>{/if}
      <button type="button" class="murot-btn murot-btn-primary" onclick={saveSettings}>
        Simpan pengaturan
      </button>
    </section>
  </div>
</div>
