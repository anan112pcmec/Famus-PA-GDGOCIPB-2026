<script lang="ts">
  import type { PageProps } from './$types';
  import { UsersDataState } from '#lib/state/global.svelte.ts';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<section
  class="flex min-h-0 min-w-0 flex-1 flex-col items-center justify-center gap-3 bg-murot-bg p-6 text-center"
>
  <h1 class="m-0 text-[22px] font-bold">Chat dengan AI</h1>
  <p class="m-0 max-w-xl text-[13px] text-murot-muted">
    Belum ada riwayat atau endpoint percakapan AI yang tersedia. Halaman ini tidak membuat jawaban
    contoh.
  </p>
  <p class="m-0 text-[12px] text-murot-muted">
    Prompt akun: {UsersDataState.ucp ? 'tersedia' : 'belum tersedia'} · Kredensial AI:
    {UsersDataState.uac ? 'tersedia' : 'belum tersedia'}
  </p>
  <a href="/asisten" class="murot-btn murot-btn-secondary">Kembali ke Asisten</a>
</section>
