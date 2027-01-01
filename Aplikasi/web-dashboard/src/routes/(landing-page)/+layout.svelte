<script lang="ts">
  import { onMount } from 'svelte';
  import type { Snippet } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { UsersDataState } from '#lib/state/global.svelte.ts';

  let { children }: { children: Snippet } = $props();
  let authReady = $state(false);

  onMount(async () => {
    if (UsersDataState.u?.id) {
      await goto('/ringkasan');
      return;
    }
    authReady = true;
  });

  const headerMode = $derived.by(() => {
    const path = page.url.pathname.replace(/\/+$/, '') || '/';
    if (path === '/') return 'home' as const;
    if (path === '/kebijakan-batasan') return 'policy' as const;
    if (path === '/himbauan') return 'advisory' as const;
    return 'auth' as const;
  });
</script>

{#if authReady}
  <div class="flex min-h-screen w-full flex-col bg-murot-bg font-sans text-murot-ink">
    <header
      class="flex flex-wrap items-center justify-between gap-2 border-b border-murot-border bg-white px-5 py-4 sm:px-8 lg:px-12 lg:py-5"
    >
      <a href="/" class="font-bold text-murot-ink no-underline hover:text-murot-ink">Murot-SCA</a>

      {#if headerMode === 'home'}
        <div class="flex flex-wrap items-center justify-between gap-2">
          <a href="/himbauan" class="hidden text-[12px] font-semibold text-murot-muted no-underline hover:text-murot-primary sm:inline-flex">
            Himbauan penguji
          </a>
          <a href="/masuk" class="murot-btn murot-btn-secondary">Masuk</a>
          <a href="/kebijakan-batasan" class="murot-btn murot-btn-primary">Daftar</a>
        </div>
      {:else if headerMode === 'policy'}
        <div class="flex items-center gap-2">
          <a href="/himbauan" class="text-[12px] font-semibold text-murot-muted no-underline hover:text-murot-primary">
            Himbauan penguji
          </a>
          <a href="/masuk" class="murot-btn murot-btn-secondary">Masuk</a>
        </div>
      {:else if headerMode === 'advisory'}
        <div class="flex items-center gap-2">
          <a href="/masuk" class="murot-btn murot-btn-secondary">Masuk</a>
          <a href="/kebijakan-batasan" class="murot-btn murot-btn-primary">Lanjut daftar</a>
        </div>
      {:else}
        <div class="flex flex-wrap items-center justify-between gap-2"></div>
      {/if}
    </header>

    {@render children()}
  </div>
{/if}
