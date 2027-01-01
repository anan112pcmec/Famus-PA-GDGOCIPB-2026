<script lang="ts">
  import type { PageProps } from './$types';
  import { LandingPageState } from './state.svelte';

  let { data }: PageProps = $props();
  const pageState = new LandingPageState();
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="flex flex-col items-center gap-5 px-5 py-[100px] text-center">
  <h1 class="m-0 max-w-[720px] text-[46px] font-bold">Chat penting tidak tenggelam lagi</h1>
  <p class="m-0 max-w-[600px] text-murot-muted">
    Asisten pribadi WhatsApp: meringkas, mengurutkan prioritas, mendeteksi spam dan ancaman, serta
    menyiapkan draf balasan yang tetap kamu setujui.
  </p>
  <a href="/kebijakan-batasan" class="murot-btn murot-btn-primary">Daftar sekarang</a>
</div>

<div class="px-12 py-4">
  <div class="grid grid-cols-3 items-start gap-3.5">
    {#each pageState.features as feature (feature.title)}
      <div
        class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
      >
        <b class="font-bold">{feature.title}</b>
        <span class="text-[13px] text-murot-muted">{feature.description}</span>
      </div>
    {/each}
  </div>
</div>
