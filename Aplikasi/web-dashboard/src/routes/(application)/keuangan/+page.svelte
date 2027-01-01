<script lang="ts">
  import type { PageProps } from './$types';
  import { KeuanganPageState } from './state.svelte';
  import { MessagesChat, UsersDataState } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
  const pageState = new KeuanganPageState();
  const allTransactions = $derived(Object.values(UsersDataState.t ?? {}));
  const periodTransactions = $derived.by(() => {
    const now = Date.now();
    const range =
      pageState.view.period === 'Minggu ini' ? 7 : pageState.view.period === 'Bulan ini' ? 30 : 0;
    return allTransactions.filter((tx) => {
      if (!range || !tx.transaction_date) return true;
      const date = new Date(tx.transaction_date).getTime();
      return Number.isFinite(date) && date >= now - range * 24 * 60 * 60 * 1000;
    });
  });
  const visibleTransactions = $derived.by(() => {
    const query = pageState.view.searchQuery.trim().toLowerCase();
    return periodTransactions.filter((tx) => {
      const isIncome = tx.type === 'INCOME';
      if (pageState.view.flowFilter === 'in' && !isIncome) return false;
      if (pageState.view.flowFilter === 'out' && isIncome) return false;
      return (
        !query || `${tx.counterparty ?? ''} ${tx.description ?? ''}`.toLowerCase().includes(query)
      );
    });
  });
  const incomeTotal = $derived(
    periodTransactions.reduce(
      (sum, tx) => sum + (tx.type === 'INCOME' ? Number(tx.amount ?? 0) : 0),
      0,
    ),
  );
  const expenseTotal = $derived(
    periodTransactions.reduce(
      (sum, tx) => sum + (tx.type === 'EXPENSE' ? Number(tx.amount ?? 0) : 0),
      0,
    ),
  );
  const totalFlow = $derived(incomeTotal + expenseTotal);
  const incomePercent = $derived(
    totalFlow === 0 ? 50 : Math.round((incomeTotal / totalFlow) * 100),
  );

  function chatUrl(messageId: string | null) {
    const message = messageId ? MessagesChat.messages?.[messageId] : undefined;
    const room = message?.chat_entities_id ?? message?.chat_jid;
    return room ? `/chat?room=${encodeURIComponent(room)}` : '/chat';
  }

  function formatAmount(amount: number | null, currency: string | null, isIncome: boolean) {
    const currencyCode = currency && /^[A-Z]{3}$/.test(currency) ? currency : 'IDR';
    const formatted = new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: currencyCode,
      maximumFractionDigits: 0,
    }).format(amount ?? 0);
    return `${isIncome ? '+' : '−'} ${formatted}`;
  }

  function formatDate(date: Date | string | null) {
    if (!date) return 'Tanggal tidak tersedia';
    const parsed = date instanceof Date ? date : new Date(date);
    return Number.isNaN(parsed.getTime())
      ? 'Tanggal tidak tersedia'
      : parsed.toLocaleDateString('id-ID');
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-3.5 p-6">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="m-0 text-[24px] font-bold">Keuangan</h1>
    <span
      class="text-[13px] {UsersDataState.us?.track_transactions
        ? 'text-murot-primary'
        : 'text-murot-muted'}"
    >
      ● Pencatatan {UsersDataState.us?.track_transactions ? 'aktif' : 'nonaktif'}
    </span>
  </div>

  <div class="flex flex-col gap-3.5">
    <div class="grid grid-cols-[1fr_auto] items-start gap-3.5">
      <div class="flex flex-wrap items-center justify-start gap-2">
        {#each pageState.blueprint.periods as period (period)}
          <button
            type="button"
            class="murot-btn {pageState.view.period === period
              ? 'murot-btn-primary'
              : 'murot-btn-secondary'}"
            onclick={() => pageState.setPeriod(period)}
          >
            {period}
          </button>
        {/each}
      </div>

      <div
        class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
      >
        <b class="font-bold">Arus uang</b>
        <div class="flex flex-wrap items-center justify-center gap-5">
          <div
            class="relative flex h-[180px] w-[180px] items-center justify-center rounded-full"
            style="background:conic-gradient(#1f5fa8 0 {incomePercent}%, #8a5200 {incomePercent}% 100%)"
          >
            <div
              class="absolute inset-9 flex flex-col items-center justify-center rounded-full bg-white"
            >
              <span class="text-[11px] text-murot-muted">Selisih</span>
              <b class="font-bold text-murot-ink">
                {formatAmount(
                  Math.abs(incomeTotal - expenseTotal),
                  'IDR',
                  incomeTotal >= expenseTotal,
                )}
              </b>
            </div>
          </div>

          <div class="flex min-w-0 flex-col gap-0">
            <button
              type="button"
              onclick={() => pageState.setFilter('in')}
              class="flex min-h-[44px] cursor-pointer items-center border-0 bg-transparent p-0 font-sans text-[13px] text-murot-blue {pageState
                .view.flowFilter === 'in'
                ? 'font-bold'
                : 'font-normal'}"
            >
              ■ Pemasukan · {formatAmount(incomeTotal, 'IDR', true)}
            </button>
            <button
              type="button"
              onclick={() => pageState.setFilter('out')}
              class="flex min-h-[44px] cursor-pointer items-center border-0 bg-transparent p-0 font-sans text-[13px] text-murot-warn {pageState
                .view.flowFilter === 'out'
                ? 'font-bold'
                : 'font-normal'}"
            >
              ■ Pengeluaran · {formatAmount(expenseTotal, 'IDR', false)}
            </button>
            <button
              type="button"
              onclick={() => pageState.setFilter('semua')}
              class="flex min-h-[44px] cursor-pointer items-center border-0 bg-transparent p-0 font-sans text-[13px] text-murot-ink {pageState
                .view.flowFilter === 'semua'
                ? 'font-bold'
                : 'font-normal'}"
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
      {#each visibleTransactions as tx (tx.id)}
        <div class="flex flex-col gap-2 rounded-[10px] border border-murot-border bg-white p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <b class="text-[13px] font-bold">{tx.counterparty ?? 'Pihak tidak diketahui'}</b>
            <span
              class="text-[11px] font-bold {tx.type === 'INCOME'
                ? 'text-murot-blue'
                : 'text-murot-warn'}"
            >
              {formatAmount(tx.amount, tx.currency, tx.type === 'INCOME')}
            </span>
          </div>
          <div class="flex-1 rounded-[10px] bg-murot-wa-bg p-2">
            <div class="w-fit rounded-lg bg-white px-2.5 py-2 text-[13px]">
              {tx.description ?? 'Tidak ada deskripsi transaksi.'}
            </div>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="text-[13px] text-murot-muted">{formatDate(tx.transaction_date)}</span>
            {#if tx.source_message_id}
              <a href={chatUrl(tx.source_message_id)} class="murot-btn murot-btn-secondary">
                Lihat di Chat
              </a>
            {/if}
          </div>
        </div>
      {:else}
        <div class="col-span-3 text-[13px] text-murot-muted">Tidak ada transaksi yang cocok.</div>
      {/each}
    </div>

    <span class="text-[13px] text-murot-muted">
      Pencatatan transaksi {UsersDataState.us?.track_transactions ? 'aktif' : 'nonaktif'} di Pengaturan.
      Foto dan dokumen juga butuh izin media.
    </span>
  </div>
</div>
