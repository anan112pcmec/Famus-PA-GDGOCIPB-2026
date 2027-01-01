<script lang="ts">
  import type { PageProps } from './$types';
  import { PromptPageState } from './state.svelte';
  import { UsersDataState } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
  const pageState = new PromptPageState();
  let threatPrompt = $state(UsersDataState.ucp?.threat_level_prompt ?? '');
  let chatTypePrompt = $state(UsersDataState.ucp?.chat_type_prompt ?? '');
  let transactionPrompt = $state(UsersDataState.ucp?.transaction_prompt ?? '');
  let statusMessage = $state('');

  const prompts = $derived({
    threat: {
      title: 'Prompt level ancaman',
      field: 'threat_level_prompt',
      value: threatPrompt,
    },
    chat_type: {
      title: 'Prompt tipe chat',
      field: 'chat_type_prompt',
      value: chatTypePrompt,
    },
    transaction: {
      title: 'Prompt transaksi',
      field: 'transaction_prompt',
      value: transactionPrompt,
    },
  });

  async function savePrompt() {
    const status = await UsersDataState.UpdateUserConstraintPrompt({
      user_id: UsersDataState.u?.id,
      threat_level_prompt: threatPrompt || null,
      chat_type_prompt: chatTypePrompt || null,
      transaction_prompt: transactionPrompt || null,
    });
    if (status === 200) {
      pageState.savePrompt();
      statusMessage = 'Prompt berhasil disimpan.';
    } else {
      statusMessage = `Gagal menyimpan prompt (${status}).`;
    }
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="m-0 text-[24px] font-bold">Prompt</h1>
    <span class="text-[13px] {pageState.view.dirty ? 'text-murot-warn' : 'text-murot-primary'}">
      ● {pageState.view.dirty ? 'Belum disimpan' : 'Tersimpan'}
    </span>
  </div>

  <p class="m-0 text-[13px] text-murot-muted">
    Prompt berikut dibaca dan diperbarui langsung dari pengaturan akun.
  </p>

  <div class="flex flex-wrap gap-2">
    <button
      type="button"
      class="murot-btn {pageState.view.activeTab === 'threat'
        ? 'murot-btn-primary'
        : 'murot-btn-secondary'}"
      onclick={() => pageState.setTab('threat')}
    >
      Level ancaman
    </button>
    <button
      type="button"
      class="murot-btn {pageState.view.activeTab === 'chat_type'
        ? 'murot-btn-primary'
        : 'murot-btn-secondary'}"
      onclick={() => pageState.setTab('chat_type')}
    >
      Tipe chat
    </button>
    <button
      type="button"
      class="murot-btn {pageState.view.activeTab === 'transaction'
        ? 'murot-btn-primary'
        : 'murot-btn-secondary'}"
      onclick={() => pageState.setTab('transaction')}
    >
      Transaksi
    </button>
  </div>

  <section
    class="flex max-w-4xl flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-4"
  >
    <h2 class="m-0 text-[16px] font-bold">{prompts[pageState.view.activeTab].title}</h2>
    <span class="text-[12px] text-murot-muted">{prompts[pageState.view.activeTab].field}</span>
    <textarea
      aria-label={prompts[pageState.view.activeTab].title}
      rows="12"
      class="box-border w-full resize-y rounded-[10px] border border-murot-border p-3 font-sans text-[13px] leading-[1.5] text-murot-ink"
      value={prompts[pageState.view.activeTab].value}
      oninput={(event) => {
        if (pageState.view.activeTab === 'threat') threatPrompt = event.currentTarget.value;
        else if (pageState.view.activeTab === 'chat_type')
          chatTypePrompt = event.currentTarget.value;
        else transactionPrompt = event.currentTarget.value;
        pageState.markDirty();
      }}></textarea>
    <div class="flex items-center justify-end gap-3">
      {#if statusMessage}<span role="status" class="text-[13px] text-murot-muted">
          {statusMessage}
        </span>{/if}
      <button type="button" class="murot-btn murot-btn-primary" onclick={savePrompt}>
        Simpan prompt
      </button>
    </div>
  </section>
</div>
