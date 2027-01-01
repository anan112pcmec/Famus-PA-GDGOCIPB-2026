<script lang="ts">
  import type { PageProps } from './$types';
  import { PromptPageState } from './state.svelte';
  import { UsersDataState } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
  const pageState = new PromptPageState();
  const promptFormat = '[MUROT_PROMPT_V1]';

  const threatDefaults = {
    low: 'Buatku, ancaman rendah itu gangguan yang tidak meminta apa-apa dariku: promosi yang tidak kuminta, broadcast, atau tautan acak dari nomor tak dikenal. Cukup ditandai di ringkasan, tidak perlu notifikasi.',
    medium:
      'Ancaman sedang kalau pengirim mulai menekan atau memancing: hadiah/undian dari nomor asing, orang mengaku kenalan yang ganti nomor, tagihan tanpa nominal jelas, ajakan investasi cepat untung. Beri peringatan dan jangan pernah balas otomatis.',
    high: 'Ancaman tinggi kalau ada bahaya nyata: diminta kode OTP/PIN, diminta transfer, file APK atau tautan login palsu, pemerasan, ancaman kekerasan, atau data pribadiku disebarkan. Beri notifikasi segera, blokir semua balasan otomatis, dan sarankan aku melapor.',
    exception:
      'Kontak dan grup berikut tidak pernah dianggap ancaman walau pesannya terlihat mirip: keluarga inti, Raka (rekan kerja), dan grup Proyek KP. Mereka memang sering mengirim tautan dan meminta transfer patungan.',
  };

  const chatDefaults = {
    spam: 'Spam buatku: promo toko yang tidak kuikuti, broadcast berantai, undangan grup judi/pinjol/trading, tawaran kerja tanpa detail, dan pesan massal dari nomor asing. Grup jual-beli komplek yang kuikuti sendiri BUKAN spam.',
    vent: 'Curhat itu cerita perasaan dari orang dekat, biasanya panjang dan sering malam hari, dengan kata seperti capek, sedih, bingung, kepikiran. Jangan diringkas dingin. Tandai penting dan sarankan aku membalas dengan empati. Keluhan soal kerjaan dari rekan tetap curhat kalau intinya perasaan.',
    work: 'Pekerjaan itu pesan dari atasan, rekan, atau klien yang berisi tugas, deadline, revisi, rapat, atau dokumen. Grup Proyek KP dan Kantor selalu dianggap pekerjaan. Naikkan urgensi kalau ada tenggat dalam 24 jam.',
    custom: '',
  };

  const transactionDefaults = {
    include:
      'Yang kuanggap transaksi: transfer bank atau e-wallet, tagihan dan cicilan, patungan atau urunan, bayar belanja atau COD, serta utang-piutang antar teman, selama ada nominal dan kesepakatan jelas.',
    exclude:
      'Yang BUKAN transaksi: tanya harga tanpa kesepakatan, promo atau diskon, angka yang bukan uang (jam, tanggal, nomor rumah), dan kabar ‘nanti kita bayar’ tanpa nominal.',
    data: 'Nominal|Arah masuk/keluar|Pihak terkait|Keperluan|Tanggal',
  };

  function parseSections(stored: string | null | undefined, defaults: Record<string, string>) {
    if (!stored || !stored.trim()) {
      return { values: { ...defaults }, legacy: null as string | null };
    }
    const normalized = stored.replace(/\r\n/g, '\n');
    if (!normalized.startsWith(`${promptFormat}\n`)) {
      return { values: { ...defaults }, legacy: normalized };
    }

    const parsed: Record<string, string> = {};
    const body = normalized.slice(promptFormat.length).trim();
    if (body) {
      for (const block of body.split(/\n\n(?=\[[A-Z_]+\]\n?)/)) {
        const match = /^\[([A-Z_]+)\]\n?([\s\S]*)$/.exec(block);
        if (!match) continue;
        parsed[match[1].toLowerCase()] = match[2].replace(/^Aksi: [^\n]*(?:\n|$)/, '');
      }
    }
    if (parsed.data) parsed.data = parsed.data.split(', ').join('|');
    return { values: { ...defaults, ...parsed }, legacy: null as string | null };
  }

  function formatSections(sections: [key: string, value: string, action?: string][]) {
    const body = sections
      .map(([key, value, action]) => {
        const actionLine = action ? `Aksi: ${action}\n` : '';
        return `[${key.toUpperCase()}]\n${actionLine}${value}`;
      })
      .join('\n\n');
    return `${promptFormat}\n\n${body}`;
  }

  const initThreat = parseSections(UsersDataState.ucp?.threat_level_prompt, threatDefaults);
  const initChat = parseSections(UsersDataState.ucp?.chat_type_prompt, chatDefaults);
  const initTx = parseSections(UsersDataState.ucp?.transaction_prompt, transactionDefaults);

  let threatLegacy = $state(initThreat.legacy);
  let threatLow = $state(initThreat.values.low);
  let threatMedium = $state(initThreat.values.medium);
  let threatHigh = $state(initThreat.values.high);
  let threatException = $state(initThreat.values.exception);

  let chatLegacy = $state(initChat.legacy);
  let chatSpam = $state(initChat.values.spam);
  let chatVent = $state(initChat.values.vent);
  let chatWork = $state(initChat.values.work);
  let customOpen = $state(Boolean(initChat.values.custom));
  let customName = $state(initChat.values.custom.split('\n', 1)[0] ?? '');
  let customPrompt = $state(initChat.values.custom.split('\n').slice(1).join('\n') ?? '');

  let txLegacy = $state(initTx.legacy);
  let txInclude = $state(initTx.values.include);
  let txExclude = $state(initTx.values.exclude);
  let txData = $state(initTx.values.data);

  let statusMessage = $state('');
  let statusIsError = $state(false);
  let testMessage = $state('Selamat! Kamu menang undian 50 juta, klik link ini untuk klaim hadiah');
  let testNotice = $state('');

  function markDirty() {
    pageState.markDirty();
    statusMessage = '';
    statusIsError = false;
  }

  function switchTab(tab: 'threat' | 'chat_type' | 'transaction') {
    pageState.setTab(tab);
    testNotice = '';
    if (tab === 'threat') {
      testMessage = 'Selamat! Kamu menang undian 50 juta, klik link ini untuk klaim hadiah';
    } else if (tab === 'chat_type') {
      testMessage = 'Bro, capek banget hari ini, kepikiran terus soal kemarin';
    } else {
      testMessage = 'Patungan makan tadi, bagianku 180rb ya, transfer ke Raka';
    }
  }

  function resetCurrentTab() {
    if (pageState.view.activeTab === 'threat') {
      threatLegacy = null;
      threatLow = threatDefaults.low;
      threatMedium = threatDefaults.medium;
      threatHigh = threatDefaults.high;
      threatException = threatDefaults.exception;
    } else if (pageState.view.activeTab === 'chat_type') {
      chatLegacy = null;
      chatSpam = chatDefaults.spam;
      chatVent = chatDefaults.vent;
      chatWork = chatDefaults.work;
      customOpen = false;
      customName = '';
      customPrompt = '';
    } else {
      txLegacy = null;
      txInclude = transactionDefaults.include;
      txExclude = transactionDefaults.exclude;
      txData = transactionDefaults.data;
    }
    markDirty();
  }

  function hasTxData(label: string) {
    return txData.split('|').includes(label);
  }

  function toggleTxData(label: string, checked: boolean) {
    const selected = new Set(txData.split('|').filter(Boolean));
    if (checked) selected.add(label);
    else selected.delete(label);
    txData = [...selected].join('|');
    markDirty();
  }

  async function savePrompt() {
    const customValue = customOpen ? `${customName}\n${customPrompt}` : '';

    const status = await UsersDataState.UpdateUserConstraintPrompt({
      user_id: UsersDataState.u?.id,
      threat_level_prompt:
        threatLegacy !== null
          ? threatLegacy || null
          : formatSections([
              ['low', threatLow, 'tandai saja'],
              ['medium', threatMedium, 'beri peringatan'],
              ['high', threatHigh, 'notifikasi segera'],
              ['exception', threatException],
            ]),
      chat_type_prompt:
        chatLegacy !== null
          ? chatLegacy || null
          : formatSections([
              ['spam', chatSpam, 'disembunyikan dari prioritas'],
              ['vent', chatVent, 'prioritas tinggi, nada empati'],
              ['work', chatWork, 'prioritas sesuai tenggat'],
              ['custom', customValue],
            ]),
      transaction_prompt:
        txLegacy !== null
          ? txLegacy || null
          : formatSections([
              ['include', txInclude],
              ['exclude', txExclude],
              ['data', txData],
            ]),
    });

    if (status === 200) {
      pageState.savePrompt();
      statusIsError = false;
      statusMessage = 'Prompt berhasil disimpan.';
    } else {
      statusIsError = true;
      statusMessage = `Gagal menyimpan prompt (${status}).`;
    }
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="box-border flex w-full min-w-0 flex-1 flex-col gap-3.5 p-6">
  <!-- Header -->
  <div class="flex flex-col gap-1">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h1 class="m-0 text-[24px] font-bold text-murot-ink">Prompt</h1>
      <span
        class="text-[13px] font-medium {pageState.view.dirty
          ? 'text-murot-warn'
          : 'text-murot-primary'}"
      >
        ● {pageState.view.dirty ? 'Belum disimpan' : 'Tersimpan'}
      </span>
    </div>
    <p class="m-0 text-[13px] leading-[1.5] text-murot-muted">
      Ajarkan asisten cara kamu menilai chat. Prompt ini dipakai saat meringkas, mengurutkan
      prioritas, dan mendeteksi risiko.
    </p>
  </div>

  <!-- Tabs -->
  <div class="flex flex-wrap gap-2">
    <button
      type="button"
      class="murot-btn {pageState.view.activeTab === 'threat'
        ? 'murot-btn-primary'
        : 'murot-btn-secondary'}"
      onclick={() => switchTab('threat')}
    >
      Level ancaman
    </button>
    <button
      type="button"
      class="murot-btn {pageState.view.activeTab === 'chat_type'
        ? 'murot-btn-primary'
        : 'murot-btn-secondary'}"
      onclick={() => switchTab('chat_type')}
    >
      Tipe chat
    </button>
    <button
      type="button"
      class="murot-btn {pageState.view.activeTab === 'transaction'
        ? 'murot-btn-primary'
        : 'murot-btn-secondary'}"
      onclick={() => switchTab('transaction')}
    >
      Transaksi
    </button>
  </div>

  <!-- 2 Kolom (pola grid-cols-3 + col-span-2 sama seperti +layout.svelte) -->
  <div class="grid w-full min-w-0 grid-cols-3 items-start gap-3">
    <!-- Kolom Kiri -->
    <div
      class="col-span-2 box-border flex min-w-0 flex-col gap-3 rounded-lg border border-murot-border bg-white p-6"
    >
      {#if pageState.view.activeTab === 'threat'}
        <div class="flex flex-col gap-1">
          <h2 class="m-0 text-[16px] font-bold text-murot-ink">threat_level_prompt</h2>
          <p class="m-0 text-xs leading-relaxed text-murot-muted">
            Jelaskan seperti apa ancaman low, medium, dan high menurut kamu.
          </p>
        </div>

        {#if threatLegacy !== null}
          <div class="flex flex-col gap-1">
            <label for="threat-legacy" class="text-xs font-bold text-murot-ink">
              Prompt tersimpan
            </label>
            <textarea
              id="threat-legacy"
              rows="12"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={threatLegacy}
              oninput={markDirty}></textarea>
          </div>
        {:else}
          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <label for="threat-low" class="flex items-center gap-1 font-bold text-murot-primary">
                <span class="inline-block h-1.5 w-1.5 flex-none bg-murot-primary"></span>
                LOW · Rendah
              </label>
              <span class="text-murot-muted">Aksi: tandai saja</span>
            </div>
            <textarea
              id="threat-low"
              rows="3"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={threatLow}
              oninput={markDirty}></textarea>
          </div>

          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <label for="threat-medium" class="flex items-center gap-1 font-bold text-murot-warn">
                <span class="inline-block h-1.5 w-1.5 flex-none bg-murot-warn"></span>
                MEDIUM · Sedang
              </label>
              <span class="text-murot-muted">Aksi: beri peringatan</span>
            </div>
            <textarea
              id="threat-medium"
              rows="3"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={threatMedium}
              oninput={markDirty}></textarea>
          </div>

          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <label for="threat-high" class="flex items-center gap-1 font-bold text-red-600">
                <span class="inline-block h-1.5 w-1.5 flex-none bg-red-600"></span>
                HIGH · Tinggi
              </label>
              <span class="text-murot-muted">Aksi: notifikasi segera</span>
            </div>
            <textarea
              id="threat-high"
              rows="3"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={threatHigh}
              oninput={markDirty}></textarea>
          </div>

          <div class="flex flex-col gap-1">
            <label for="threat-exception" class="text-xs font-bold text-murot-ink">
              Pengecualian
            </label>
            <textarea
              id="threat-exception"
              rows="2"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={threatException}
              oninput={markDirty}></textarea>
          </div>
        {/if}
      {:else if pageState.view.activeTab === 'chat_type'}
        <div class="flex flex-col gap-1">
          <h2 class="m-0 text-[16px] font-bold text-murot-ink">chat_type_prompt</h2>
          <p class="m-0 text-xs leading-relaxed text-murot-muted">
            Jelaskan tipe obrolan menurut kamu, karena tiap orang punya batas yang beda.
          </p>
        </div>

        {#if chatLegacy !== null}
          <div class="flex flex-col gap-1">
            <label for="chat-legacy" class="text-xs font-bold text-murot-ink">
              Prompt tersimpan
            </label>
            <textarea
              id="chat-legacy"
              rows="12"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={chatLegacy}
              oninput={markDirty}></textarea>
          </div>
        {:else}
          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <label for="chat-spam" class="flex items-center gap-1 font-bold text-red-600">
                <span class="inline-block h-1.5 w-1.5 flex-none bg-red-600"></span>
                SPAM
              </label>
              <span class="text-murot-muted">Disembunyikan dari prioritas</span>
            </div>
            <textarea
              id="chat-spam"
              rows="3"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={chatSpam}
              oninput={markDirty}></textarea>
          </div>

          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <label for="chat-vent" class="flex items-center gap-1 font-bold text-blue-700">
                <span class="inline-block h-1.5 w-1.5 flex-none bg-blue-700"></span>
                CURHAT
              </label>
              <span class="text-murot-muted">Prioritas tinggi, nada empati</span>
            </div>
            <textarea
              id="chat-vent"
              rows="4"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={chatVent}
              oninput={markDirty}></textarea>
          </div>

          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <label for="chat-work" class="flex items-center gap-1 font-bold text-murot-primary">
                <span class="inline-block h-1.5 w-1.5 flex-none bg-murot-primary"></span>
                PEKERJAAN
              </label>
              <span class="text-murot-muted">Prioritas sesuai tenggat</span>
            </div>
            <textarea
              id="chat-work"
              rows="3"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={chatWork}
              oninput={markDirty}></textarea>
          </div>

          {#if customOpen}
            <div class="flex flex-col gap-3 rounded-lg border border-murot-border bg-murot-bg p-4">
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-bold text-murot-ink">Tipe sendiri</span>
                <button
                  type="button"
                  class="cursor-pointer border-0 bg-transparent p-0 text-xs font-medium text-red-600 hover:underline"
                  onclick={() => {
                    customOpen = false;
                    customName = '';
                    customPrompt = '';
                    markDirty();
                  }}
                >
                  Hapus
                </button>
              </div>
              <div class="flex flex-col gap-1">
                <label for="custom-name" class="text-xs font-medium text-murot-ink">
                  Nama tipe
                </label>
                <input
                  id="custom-name"
                  class="box-border w-full min-w-0 rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] text-murot-ink outline-none focus:border-murot-primary"
                  bind:value={customName}
                  oninput={markDirty}
                />
              </div>
              <div class="flex flex-col gap-1">
                <label for="custom-prompt" class="text-xs font-medium text-murot-ink">
                  Aturan tipe
                </label>
                <textarea
                  id="custom-prompt"
                  rows="2"
                  class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
                  bind:value={customPrompt}
                  oninput={markDirty}></textarea>
              </div>
            </div>
          {/if}

          <div class="flex">
            <button
              type="button"
              class="murot-btn murot-btn-secondary"
              onclick={() => {
                customOpen = true;
                markDirty();
              }}
            >
              + Tambah tipe sendiri
            </button>
          </div>
        {/if}
      {:else}
        <div class="flex flex-col gap-1">
          <h2 class="m-0 text-[16px] font-bold text-murot-ink">transaction_prompt</h2>
          <p class="m-0 text-xs leading-relaxed text-murot-muted">
            Jelaskan apa yang dianggap transaksi menurut kamu.
          </p>
        </div>

        {#if txLegacy !== null}
          <div class="flex flex-col gap-1">
            <label for="tx-legacy" class="text-xs font-bold text-murot-ink">
              Prompt tersimpan
            </label>
            <textarea
              id="tx-legacy"
              rows="12"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={txLegacy}
              oninput={markDirty}></textarea>
          </div>
        {:else}
          <div class="flex flex-col gap-1">
            <label for="tx-include" class="text-xs font-bold text-murot-ink">
              Yang dihitung transaksi
            </label>
            <textarea
              id="tx-include"
              rows="3"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={txInclude}
              oninput={markDirty}></textarea>
          </div>

          <div class="flex flex-col gap-1">
            <label for="tx-exclude" class="text-xs font-bold text-murot-ink">
              Yang bukan transaksi
            </label>
            <textarea
              id="tx-exclude"
              rows="3"
              class="box-border w-full min-w-0 resize-y rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] leading-[1.5] text-murot-ink outline-none focus:border-murot-primary"
              bind:value={txExclude}
              oninput={markDirty}></textarea>
          </div>

          <div class="flex flex-col gap-2">
            <span class="text-xs font-bold text-murot-ink">Data yang dicatat</span>
            <div class="flex flex-wrap gap-2">
              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-murot-border bg-white px-3 py-2 text-xs text-murot-ink hover:bg-murot-surface-muted"
              >
                <input
                  type="checkbox"
                  class="h-4 w-4 cursor-pointer accent-blue-600"
                  checked={hasTxData('Nominal')}
                  onchange={(e) => toggleTxData('Nominal', e.currentTarget.checked)}
                />
                Nominal
              </label>

              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-murot-border bg-white px-3 py-2 text-xs text-murot-ink hover:bg-murot-surface-muted"
              >
                <input
                  type="checkbox"
                  class="h-4 w-4 cursor-pointer accent-blue-600"
                  checked={hasTxData('Arah masuk/keluar')}
                  onchange={(e) => toggleTxData('Arah masuk/keluar', e.currentTarget.checked)}
                />
                Arah masuk/keluar
              </label>

              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-murot-border bg-white px-3 py-2 text-xs text-murot-ink hover:bg-murot-surface-muted"
              >
                <input
                  type="checkbox"
                  class="h-4 w-4 cursor-pointer accent-blue-600"
                  checked={hasTxData('Pihak terkait')}
                  onchange={(e) => toggleTxData('Pihak terkait', e.currentTarget.checked)}
                />
                Pihak terkait
              </label>

              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-murot-border bg-white px-3 py-2 text-xs text-murot-ink hover:bg-murot-surface-muted"
              >
                <input
                  type="checkbox"
                  class="h-4 w-4 cursor-pointer accent-blue-600"
                  checked={hasTxData('Keperluan')}
                  onchange={(e) => toggleTxData('Keperluan', e.currentTarget.checked)}
                />
                Keperluan
              </label>

              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-murot-border bg-white px-3 py-2 text-xs text-murot-ink hover:bg-murot-surface-muted"
              >
                <input
                  type="checkbox"
                  class="h-4 w-4 cursor-pointer accent-blue-600"
                  checked={hasTxData('Tanggal')}
                  onchange={(e) => toggleTxData('Tanggal', e.currentTarget.checked)}
                />
                Tanggal
              </label>

              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-murot-border bg-white px-3 py-2 text-xs text-murot-ink hover:bg-murot-surface-muted"
              >
                <input
                  type="checkbox"
                  class="h-4 w-4 cursor-pointer accent-blue-600"
                  checked={hasTxData('Status lunas')}
                  onchange={(e) => toggleTxData('Status lunas', e.currentTarget.checked)}
                />
                Status lunas
              </label>
            </div>
            <p class="m-0 text-xs text-murot-muted">Hasilnya otomatis masuk ke halaman Keuangan.</p>
          </div>
        {/if}
      {/if}

      <!-- Tombol Bawah -->
      <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
        <div>
          {#if statusMessage}
            <span
              role="status"
              class="text-xs {statusIsError ? 'text-red-600' : 'text-murot-primary'}"
            >
              {statusMessage}
            </span>
          {/if}
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button type="button" class="murot-btn murot-btn-secondary" onclick={resetCurrentTab}>
            Reset ke bawaan
          </button>
          <button type="button" class="murot-btn murot-btn-primary" onclick={savePrompt}>
            Simpan prompt
          </button>
        </div>
      </div>
    </div>

    <!-- Kolom Kanan -->
    <div class="flex min-w-0 flex-col gap-3">
      <!-- Uji prompt -->
      <div
        class="box-border flex min-w-0 flex-col gap-3 rounded-lg border border-murot-border bg-white p-6"
      >
        <div class="flex flex-col gap-1">
          <h2 class="m-0 text-[16px] font-bold text-murot-ink">Uji prompt</h2>
          <p class="m-0 text-xs leading-relaxed text-murot-muted">
            Coba satu pesan untuk lihat bagaimana asisten menilainya.
          </p>
        </div>

        <input
          aria-label="Contoh pesan"
          class="box-border w-full min-w-0 rounded-lg border border-murot-border bg-white px-3 py-2 font-sans text-[13px] text-murot-ink outline-none focus:border-murot-primary"
          bind:value={testMessage}
          oninput={() => (testNotice = '')}
        />

        <button
          type="button"
          class="murot-btn murot-btn-primary w-full justify-center text-center"
          onclick={() => (testNotice = 'Contoh hasil di bawah ini hanya pratinjau mockup.')}
        >
          Uji
        </button>

        <div class="flex flex-col gap-1 rounded-lg border border-murot-border bg-murot-bg p-3">
          {#if pageState.view.activeTab === 'threat'}
            <span class="flex items-center gap-1 text-xs font-bold text-murot-warn">
              <span class="inline-block h-1.5 w-1.5 flex-none bg-murot-warn"></span>
              MEDIUM
            </span>
            <p class="m-0 text-[13px] font-medium leading-relaxed text-murot-ink">
              Hadiah dari nomor tak dikenal.
            </p>
            <p class="m-0 text-xs leading-relaxed text-murot-muted">
              Aksi: beri peringatan, jangan balas otomatis.
            </p>
          {:else if pageState.view.activeTab === 'chat_type'}
            <span class="flex items-center gap-1 text-xs font-bold text-blue-700">
              <span class="inline-block h-1.5 w-1.5 flex-none bg-blue-700"></span>
              CURHAT
            </span>
            <p class="m-0 text-[13px] font-medium leading-relaxed text-murot-ink">
              Cerita perasaan dari orang dekat.
            </p>
            <p class="m-0 text-xs leading-relaxed text-murot-muted">
              Aksi: tandai penting, sarankan balasan empati.
            </p>
          {:else}
            <span class="text-xs font-bold text-murot-warn">− Rp180.000 · TRANSAKSI</span>
            <p class="m-0 text-[13px] font-medium leading-relaxed text-murot-ink">
              Patungan makan, pihak: Raka.
            </p>
            <p class="m-0 text-xs leading-relaxed text-murot-muted">
              Aksi: catat ke Keuangan, status belum lunas.
            </p>
          {/if}

          {#if testNotice}
            <p
              role="status"
              class="m-0 border-t border-murot-surface-muted pt-1 text-xs text-murot-muted"
            >
              {testNotice}
            </p>
          {/if}
        </div>
      </div>

      <!-- Tips menulis -->
      <div
        class="box-border flex min-w-0 flex-col gap-2.5 rounded-lg border border-murot-border bg-white p-6"
      >
        <h2 class="m-0 text-[16px] font-bold text-murot-ink">Tips menulis</h2>
        {#if pageState.view.activeTab === 'threat'}
          <ul
            class="m-0 flex list-none flex-col gap-2 p-0 text-xs leading-relaxed text-murot-muted"
          >
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Tulis dengan contoh nyata dari chat yang pernah kamu terima.</span>
            </li>
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Sebut tindakan yang diminta (OTP, transfer, klik link).</span>
            </li>
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Pisahkan batas medium dan high dengan jelas.</span>
            </li>
          </ul>
        {:else if pageState.view.activeTab === 'chat_type'}
          <ul
            class="m-0 flex list-none flex-col gap-2 p-0 text-xs leading-relaxed text-murot-muted"
          >
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Beri contoh kata atau situasi, bukan hanya definisi.</span>
            </li>
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Sebut grup atau kontak yang selalu masuk tipe tertentu.</span>
            </li>
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Tulis juga yang bukan tipe itu, supaya tidak salah tebak.</span>
            </li>
          </ul>
        {:else}
          <ul
            class="m-0 flex list-none flex-col gap-2 p-0 text-xs leading-relaxed text-murot-muted"
          >
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Sebut jenis transaksi yang paling sering kamu alami.</span>
            </li>
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Tulis contoh angka yang bukan uang.</span>
            </li>
            <li class="flex items-start gap-2">
              <span aria-hidden="true">•</span>
              <span>Pilih data yang mau dicatat, sisanya diabaikan.</span>
            </li>
          </ul>
        {/if}
      </div>
    </div>
  </div>
</div>
