<script lang="ts">
  import type { PageProps } from './$types';
  import { RingkasanPageState } from './state.svelte';
  import { MessagesChat, UsersDataState } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
  const pageState = new RingkasanPageState();
  const messages = $derived(Object.values(MessagesChat.messages ?? {}));
  const transactions = $derived(Object.values(UsersDataState.t ?? {}));
  const scheduledChats = $derived(Object.values(UsersDataState.sc ?? {}));

  function timestamp(value: Date | string | null) {
    if (!value) return 0;
    const date = value instanceof Date ? value : new Date(value);
    return Number.isNaN(date.getTime()) ? 0 : date.getTime();
  }

  const periodMessages = $derived.by(() => {
    const now = new Date();
    const start = new Date(now);
    if (pageState.view.period === 'Hari ini') start.setHours(0, 0, 0, 0);
    else start.setDate(start.getDate() - (pageState.view.period === '7 hari' ? 7 : 30));
    return messages.filter((message) => timestamp(message.created_at) >= start.getTime());
  });
  const periodTransactions = $derived.by(() => {
    const start = new Date();
    if (pageState.view.period === 'Hari ini') start.setHours(0, 0, 0, 0);
    else start.setDate(start.getDate() - (pageState.view.period === '7 hari' ? 7 : 30));
    return transactions.filter(
      (transaction) => timestamp(transaction.transaction_date) >= start.getTime(),
    );
  });

  const importantMessages = $derived.by(() => {
    const urgencyRank = (urgency: string | null) =>
      urgency === 'HIGH' ? 3 : urgency === 'MEDIUM' ? 2 : urgency === 'LOW' ? 1 : 0;
    return [...periodMessages]
      .sort((a, b) => {
        if (pageState.view.sort === 'terbaru') {
          return timestamp(b.created_at) - timestamp(a.created_at);
        }
        const urgencyDifference = urgencyRank(b.urgency) - urgencyRank(a.urgency);
        return urgencyDifference || timestamp(b.created_at) - timestamp(a.created_at);
      })
      .slice(0, 8);
  });

  function countBy(values: string[]) {
    const counts = new Map<string, number>();
    for (const value of values) counts.set(value, (counts.get(value) ?? 0) + 1);
    const maxCount = Math.max(0, ...counts.values());
    return Array.from(counts, ([label, count]) => ({
      label,
      count,
      percent: maxCount === 0 ? 0 : Math.round((count / maxCount) * 100),
    })).sort((a, b) => b.count - a.count);
  }

  const chatTypeCounts = $derived(
    countBy(periodMessages.map((message) => message.chat_type ?? 'UNKNOWN')),
  );
  const relationCounts = $derived(
    countBy(periodMessages.map((message) => message.relation ?? 'UNKNOWN')),
  );
  const activeEntities = $derived.by(() =>
    Object.values(UsersDataState.ce ?? {})
      .map((entity) => ({
        name: entity.display_name ?? entity.nomor ?? entity.wa_jid ?? 'Tanpa nama',
        count: periodMessages.filter((message) => message.chat_entities_id === entity.id).length,
      }))
      .sort((a, b) => b.count - a.count)
      .slice(0, 4),
  );
  const urgentCount = $derived(
    periodMessages.filter((message) => message.urgency === 'HIGH').length,
  );
  const importantCount = $derived(
    periodMessages.filter((message) => message.urgency === 'MEDIUM').length,
  );
  const spamCount = $derived(
    periodMessages.filter((message) => message.chat_type === 'SPAM').length,
  );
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

  function messageCount(message: (typeof messages)[number]) {
    return periodMessages.filter(
      (item) =>
        (message.chat_entities_id && item.chat_entities_id === message.chat_entities_id) ||
        (message.chat_jid && item.chat_jid === message.chat_jid),
    ).length;
  }

  function messageColor(urgency: string | null) {
    return urgency === 'HIGH'
      ? { bg: '#fce8e6', border: '#a3261b', text: '#a3261b' }
      : urgency === 'MEDIUM'
        ? { bg: '#fff2dd', border: '#8a5200', text: '#8a5200' }
        : { bg: '#e5f1eb', border: '#17694a', text: '#17694a' };
  }

  function formatAmount(amount: number, isIncome: boolean) {
    const value = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(
      Math.abs(amount),
    );
    return `${isIncome ? '+' : '−'} Rp${value}`;
  }

  function timeLabel(value: Date | string | null) {
    const time = timestamp(value);
    return time ? new Date(time).toLocaleString('id-ID') : 'Waktu tidak tersedia';
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex min-w-0 flex-1 flex-col gap-4 p-6">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="m-0 text-[24px] font-bold">Ringkasan</h1>
    <span class="text-[13px] text-murot-primary">
      ● {UsersDataState.bs?.status ?? 'Status bot tidak tersedia'}
    </span>
  </div>

  <div class="flex flex-wrap gap-2">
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
    <div class="flex items-center px-2 text-[12px] text-murot-muted">
      Data dari UsersDataState dan pesan tersimpan
    </div>
  </div>

  <section class="flex min-w-0 flex-col gap-2.5">
    <div class="flex flex-wrap items-center justify-between gap-2.5">
      <div>
        <h2 class="m-0 text-[16px] font-bold">Chat penting</h2>
        <span class="text-[12px] text-murot-muted">Pesan berurgensi tertinggi dalam periode</span>
      </div>
      <div class="flex gap-1.5">
        <button
          type="button"
          class="murot-btn {pageState.view.sort === 'skor'
            ? 'murot-btn-primary'
            : 'murot-btn-secondary'}"
          onclick={() => pageState.setSort('skor')}
        >
          Urgensi
        </button>
        <button
          type="button"
          class="murot-btn {pageState.view.sort === 'terbaru'
            ? 'murot-btn-primary'
            : 'murot-btn-secondary'}"
          onclick={() => pageState.setSort('terbaru')}
        >
          Terbaru
        </button>
        <button
          type="button"
          class="murot-btn {pageState.view.sort === 'urgent'
            ? 'murot-btn-primary'
            : 'murot-btn-secondary'}"
          onclick={() => pageState.setSort('urgent')}
        >
          Urgent dulu
        </button>
      </div>
    </div>
    <div class="murot-strip flex snap-x snap-proximity gap-3 overflow-x-auto pb-2.5">
      {#each importantMessages as message (message.id)}
        <a
          href="/chat?room={message.chat_entities_id ?? message.chat_jid ?? ''}"
          class="box-border flex w-[240px] flex-none snap-start flex-col gap-2 rounded-xl border p-3 text-murot-ink no-underline"
          style="border-color:{messageColor(message.urgency).border};background:{messageColor(
            message.urgency,
          ).bg}"
        >
          <span class="flex justify-between gap-2">
            <b class="text-[14px]">
              {message.chat_name ?? message.sender_name ?? message.nomor ?? 'Chat'}
            </b>
            <span class="rounded-full bg-white px-2 py-1 text-[11px] font-bold">
              {messageCount(message)}
            </span>
          </span>
          <span class="line-clamp-3 flex-1 text-[13px] leading-[1.45]">
            {message.text ?? (message.has_media ? 'Media' : 'Pesan kosong')}
          </span>
          <span class="text-[11px] font-bold" style="color:{messageColor(message.urgency).text}">
            {message.relation ?? 'UNKNOWN'} · {message.urgency ?? 'Tanpa urgensi'}
          </span>
          <span class="text-[11px] text-murot-muted">{timeLabel(message.created_at)}</span>
        </a>
      {:else}
        <p class="m-0 text-[13px] text-murot-muted">Belum ada pesan tersimpan pada periode ini.</p>
      {/each}
    </div>
  </section>

  <div class="grid grid-cols-[1.5fr_1fr_1fr] items-stretch gap-3.5">
    <section
      class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <h2 class="m-0 text-[14px] font-bold">Rangkuman AI</h2>
      <p class="m-0 text-[13px] leading-[1.6] text-murot-muted">
        Belum ada rangkuman AI tersimpan dari backend.
      </p>
    </section>
    <section
      class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <h2 class="m-0 text-[14px] font-bold">Chat paling aktif</h2>
      {#each activeEntities as entity (entity.name)}
        <div
          class="flex justify-between gap-2 border-t border-murot-surface-muted pt-2 text-[13px]"
        >
          <span class="text-murot-muted">{entity.name}</span><b>{entity.count} pesan</b>
        </div>
      {:else}
        <span class="text-[13px] text-murot-muted">Belum ada data relasi.</span>
      {/each}
    </section>
    <section
      class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <h2 class="m-0 text-[14px] font-bold">Aktivitas asisten</h2>
      <div class="flex justify-between gap-2 text-[13px]">
        <span class="text-murot-muted">Balasan otomatis</span><b>
          {UsersDataState.us?.auto_reply_enabled ? 'Aktif' : 'Nonaktif'}
        </b>
      </div>
      <div class="flex justify-between gap-2 text-[13px]">
        <span class="text-murot-muted">Balas saat online</span><b>
          {UsersDataState.us?.reply_when_online ? 'Aktif' : 'Nonaktif'}
        </b>
      </div>
      <div class="flex justify-between gap-2 text-[13px]">
        <span class="text-murot-muted">Pesan terjadwal</span><b>{scheduledChats.length}</b>
      </div>
    </section>
  </div>

  <div class="grid grid-cols-5 items-stretch gap-3.5">
    {#each [{ label: 'Pesan', value: periodMessages.length, color: '#141a17' }, { label: 'Urgensi tinggi', value: urgentCount, color: '#a3261b' }, { label: 'Urgensi sedang', value: importantCount, color: '#8a5200' }, { label: 'Spam', value: spamCount, color: '#a3261b' }, { label: 'Transaksi', value: periodTransactions.length, color: '#141a17' }] as kpi (kpi.label)}
      <div
        class="flex min-w-0 flex-col gap-1.5 rounded-[10px] border border-murot-border bg-white p-3.5"
      >
        <span class="text-[13px] text-murot-muted">{kpi.label}</span>
        <b class="text-[24px] font-bold" style="color:{kpi.color}">{kpi.value}</b>
      </div>
    {/each}
  </div>

  <div class="grid grid-cols-3 items-stretch gap-3.5">
    <section
      class="flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <h2 class="m-0 text-[14px] font-bold">Jenis chat</h2>
      {#each chatTypeCounts as item (item.label)}
        <div class="flex flex-col gap-1">
          <div class="flex justify-between text-[12px]">
            <span>{item.label}</span><b>{item.count}</b>
          </div>
          <div class="h-2 rounded bg-murot-surface-muted">
            <div class="h-2 rounded bg-murot-primary" style="width:{item.percent}%"></div>
          </div>
        </div>
      {:else}<span class="text-[13px] text-murot-muted">Belum ada klasifikasi chat.</span>{/each}
    </section>
    <section
      class="flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <h2 class="m-0 text-[14px] font-bold">Pesan per relasi</h2>
      {#each relationCounts as item (item.label)}
        <div class="flex flex-col gap-1">
          <div class="flex justify-between text-[12px]">
            <span>{item.label}</span><b>{item.count}</b>
          </div>
          <div class="h-2 rounded bg-murot-surface-muted">
            <div class="h-2 rounded bg-murot-primary" style="width:{item.percent}%"></div>
          </div>
        </div>
      {:else}<span class="text-[13px] text-murot-muted">Belum ada klasifikasi relasi.</span>{/each}
    </section>
    <section
      class="flex min-w-0 flex-col gap-3 rounded-[10px] border border-murot-border bg-white p-3.5"
    >
      <h2 class="m-0 text-[14px] font-bold">Arus transaksi</h2>
      <div class="flex justify-between text-[13px]">
        <span class="text-murot-muted">Pemasukan</span><b class="text-murot-blue">
          {formatAmount(incomeTotal, true)}
        </b>
      </div>
      <div class="flex justify-between text-[13px]">
        <span class="text-murot-muted">Pengeluaran</span><b class="text-murot-warn">
          {formatAmount(expenseTotal, false)}
        </b>
      </div>
      <div class="flex justify-between border-t border-murot-surface-muted pt-2 text-[13px]">
        <span class="text-murot-muted">Jumlah catatan</span><b>{periodTransactions.length}</b>
      </div>
      <a href="/keuangan" class="murot-btn murot-btn-secondary self-start">Buka Keuangan</a>
    </section>
  </div>
</div>
