<script lang="ts">
  import type { PageProps } from './$types';
  import { MasukPageState } from './state.svelte';

  let { data }: PageProps = $props();
  const pageState = new MasukPageState();
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="m-auto box-border w-full max-w-[380px] p-4">
  <div
    class="flex min-w-0 flex-col gap-2.5 rounded-[10px] border border-murot-border bg-white p-3.5"
  >
    <h1 class="m-0 text-[22px] font-bold">Masuk</h1>
    <input
      type="email"
      aria-label="Email"
      placeholder="Email"
      class="murot-input"
      value={pageState.form.email}
      oninput={(e) => pageState.setField('email', (e.currentTarget as HTMLInputElement).value)}
    />
    <input
      type="password"
      aria-label="Kata sandi"
      placeholder="Kata sandi"
      class="murot-input"
      value={pageState.form.kataSandi}
      oninput={(e) => pageState.setField('kataSandi', (e.currentTarget as HTMLInputElement).value)}
    />
    {#if pageState.message}
      <p role="alert" class="m-0 text-[13px] text-murot-danger">{pageState.message}</p>
    {/if}
    <a
      href="/pairing"
      class="murot-btn murot-btn-primary"
      onclick={(e) => pageState.submitMasuk(e)}
    >
      Masuk
    </a>
    <span class="text-[13px] text-murot-muted">Belum punya akun?</span>
    <a href="/kebijakan-batasan" class="murot-btn murot-btn-secondary">Daftar</a>
  </div>
</div>
