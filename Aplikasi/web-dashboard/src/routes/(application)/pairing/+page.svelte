<script lang="ts">
  import { onDestroy } from 'svelte';
  import type { PageProps } from './$types';
  import { PairingPageState } from './state.svelte';

  let { data }: PageProps = $props();
  const pageState = new PairingPageState();

  onDestroy(() => {
    pageState.destroy();
  });

  const isActive = $derived(pageState.view.phase !== 'UNPAIRED');
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex flex-col gap-4 p-6">
  <h1 class="m-0 text-[22px] font-bold">WhatsApp</h1>

  <button
    type="button"
    aria-label="Hubungkan WhatsApp"
    onclick={() => pageState.togglePower()}
    class="flex cursor-pointer flex-col items-center gap-3 self-center border-0 bg-transparent p-0"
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
      class="text-center text-[16px] font-bold tracking-[2px] {pageState.view.phase === 'PAIRED'
        ? 'text-murot-primary'
        : pageState.view.phase === 'PAIRING'
          ? 'text-murot-warn'
          : 'text-murot-muted'}"
    >
      {pageState.view.phase}
    </span>
  </button>

  {#if pageState.view.phase === 'PAIRING'}
    <div class="self-center rounded-[10px] border border-murot-border bg-white p-3.5 text-center">
      <div class="text-[13px] text-murot-muted">Kode pairing</div>
      <div class="text-[30px] font-bold tracking-[4px]">
        {pageState.view.pairingCode}
      </div>
      <div class="text-[13px] text-murot-muted">
        WhatsApp › Perangkat tertaut › Tautkan dengan nomor telepon
      </div>
    </div>
  {/if}

  <b class="font-bold">Chat masuk hari ini (data contoh)</b>

  <div class="grid grid-cols-2 gap-3">
    {#each pageState.dailyStats as stat (stat.label)}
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
    {/each}
  </div>
</div>
