<script lang="ts">
  import { onMount } from 'svelte';
  import type { PageProps } from './$types';
  import { ConfigCache } from '#lib/cache/config.ts';
  import { BotWhatsappState, MessagesChat, UsersDataState } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
  let connectionMessage = $state('');

  const pairingCode = $derived(BotWhatsappState.pairing_code);
  const phase = $derived.by(() => {
    if (BotWhatsappState.isPairing() || Boolean(pairingCode)) {
      return 'PAIRING';
    }
    if (BotWhatsappState.isUnpairing()) {
      return 'UNPAIRING';
    }
    if (BotWhatsappState.isPaired()) {
      return 'PAIRED';
    }
    return 'UNPAIRED';
  });
  const isActive = $derived(phase !== 'UNPAIRED');
  const isBusy = $derived(phase === 'PAIRING' || phase === 'UNPAIRING');

  function hasGeminiApiKey(): boolean {
    const credential = UsersDataState.uac?.gemini_api_key_enc;
    if (typeof credential === 'string') {
      if (!credential.trim()) return false;
      try {
        return atob(credential).trim().length > 0;
      } catch {
        return false;
      }
    }
    if (credential instanceof Uint8Array) {
      return new TextDecoder().decode(credential).trim().length > 0;
    }
    return false;
  }

  const dailyStats = $derived.by(() => {
    const startOfDay = new Date();
    startOfDay.setHours(0, 0, 0, 0);
    const counts = new Map<string, number>();
    for (const message of Object.values(MessagesChat.messages ?? {})) {
      const createdAt = message.created_at ? new Date(message.created_at) : null;
      if (!createdAt || Number.isNaN(createdAt.getTime()) || createdAt < startOfDay) continue;
      const relation = message.relation ?? 'UNKNOWN';
      counts.set(relation, (counts.get(relation) ?? 0) + 1);
    }
    const maxCount = Math.max(0, ...counts.values());
    return Array.from(counts, ([label, count]) => ({
      label,
      count,
      percent: maxCount === 0 ? 0 : Math.round((count / maxCount) * 100),
    })).sort((a, b) => b.count - a.count);
  });

  function checkConnectionStatus(ws: WebSocket) {
    const status = BotWhatsappState.CheckStatus(UsersDataState.u ?? {});
    connectionMessage = status === 200 ? '' : `Gagal memeriksa status bot (${status}).`;
    if (ws.readyState !== WebSocket.OPEN) {
      connectionMessage = 'Koneksi bot terputus.';
    }
  }

  onMount(() => {
    let ws = BotWhatsappState.wsconnection;
    try {
      if (!ws || ws.readyState === WebSocket.CLOSED) {
        ws = new WebSocket(ConfigCache.BotWhatsapp.replace(/^http/, 'ws'));
        BotWhatsappState.AddWebSocketConnection(ws);
      } else {
        BotWhatsappState.AddWebSocketConnection(ws);
      }

      const connection = ws;
      const handleError = () => {
        connectionMessage = 'Tidak dapat terhubung ke layanan WhatsApp.';
      };
      const handleClose = () => {
        connectionMessage = 'Koneksi bot terputus.';
      };
      const handleOpen = () => checkConnectionStatus(connection);
      connection.addEventListener('error', handleError);
      connection.addEventListener('close', handleClose);
      if (ws.readyState === WebSocket.OPEN) {
        checkConnectionStatus(connection);
      } else {
        connection.addEventListener('open', handleOpen, { once: true });
      }

      return () => {
        connection.removeEventListener('error', handleError);
        connection.removeEventListener('close', handleClose);
        connection.removeEventListener('open', handleOpen);
      };
    } catch (error) {
      connectionMessage =
        error instanceof Error ? error.message : 'Tidak dapat terhubung ke layanan WhatsApp.';
    }
  });

  function togglePairing() {
    if (isBusy) return;

    if (phase !== 'PAIRED' && !hasGeminiApiKey()) {
      connectionMessage = 'Tambahkan API key Gemini di halaman Kredensial sebelum pairing.';
      return;
    }

    const user = UsersDataState.u;
    if (!user?.id) {
      connectionMessage = 'Sesi pengguna tidak tersedia. Silakan masuk kembali.';
      return;
    }
    const status =
      phase === 'PAIRED' ? BotWhatsappState.Unpairing(user) : BotWhatsappState.Pairing(user);
    connectionMessage = status === 200 ? '' : `Permintaan pairing gagal dikirim (${status}).`;
  }
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex flex-col gap-4 p-6">
  <h1 class="m-0 text-[22px] font-bold">WhatsApp</h1>

  <button
    type="button"
    aria-label="Hubungkan WhatsApp"
    disabled={isBusy}
    onclick={togglePairing}
    class="flex flex-col items-center gap-3 self-center border-0 bg-transparent p-0 {isBusy
      ? 'cursor-not-allowed opacity-70'
      : 'cursor-pointer'}"
  >
    <span
      class="flex h-24 w-24 items-center justify-center rounded-full border-2 bg-white shadow-[0_4px_12px_#0002] {isActive
        ? 'border-murot-primary text-murot-primary'
        : 'border-murot-border text-murot-danger'}"
    >
      <svg
        width="44"
        height="44"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2.4"
        stroke-linecap="round"
        aria-hidden="true"
      >
        <path d="M12 3v8"></path>
        <path d="M6.3 6.6a8 8 0 1 0 11.4 0"></path>
      </svg>
    </span>
    <span
      aria-live="polite"
      class="text-center text-[16px] font-bold tracking-[2px] {phase === 'PAIRED'
        ? 'text-murot-primary'
        : phase === 'PAIRING' || phase === 'UNPAIRING'
          ? 'text-murot-warn'
          : 'text-murot-muted'}"
    >
      {phase}
    </span>
  </button>

  {#if phase === 'PAIRING' && pairingCode}
    <div class="self-center rounded-[10px] border border-murot-border bg-white p-3.5 text-center">
      <div class="text-[13px] text-murot-muted">Kode pairing</div>
      <div class="text-[30px] font-bold tracking-[4px]">
        {pairingCode}
      </div>
      <div class="text-[13px] text-murot-muted">
        WhatsApp › Perangkat tertaut › Tautkan dengan nomor telepon
      </div>
    </div>
  {/if}

  {#if connectionMessage}
    <p role="status" class="m-0 self-center text-[13px] text-murot-muted">{connectionMessage}</p>
  {/if}

  <b class="font-bold">Chat masuk hari ini</b>

  <div class="grid grid-cols-2 gap-3">
    {#each dailyStats as stat (stat.label)}
      <div class="flex items-center gap-4 rounded-[10px] border border-murot-border bg-white p-3.5">
        <div class="w-[110px]">
          <span class="text-[13px] text-murot-muted">{stat.label}</span><br />
          <b class="text-[26px] font-bold">{stat.count}</b>
        </div>
        <div
          role="img"
          aria-label="{stat.label} {stat.count} pesan"
          class="h-4 flex-1 rounded-lg bg-murot-surface-muted"
        >
          <div class="h-4 rounded-lg bg-murot-primary" style="width:{stat.percent}%"></div>
        </div>
      </div>
    {:else}
      <p class="col-span-2 m-0 text-[13px] text-murot-muted">Belum ada pesan masuk hari ini.</p>
    {/each}
  </div>
</div>
