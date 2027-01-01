<script lang="ts">
  import type { PageProps } from './$types';
  import { MasukPageState } from './state.svelte';

  let { data }: PageProps = $props();
  const pageState = new MasukPageState();
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<main class="mx-auto grid min-h-[calc(100vh-74px)] w-full max-w-[1080px] flex-1 items-center gap-8 px-5 py-8 sm:px-8 lg:grid-cols-[0.85fr_1fr] lg:gap-16 lg:py-12">
  <section class="mx-auto box-border w-full max-w-[440px]">
    <div class="flex flex-col gap-5 rounded-[18px] border border-murot-border bg-white p-5 shadow-[0_16px_50px_rgba(27,57,42,0.08)] sm:p-7">
      <div class="flex flex-col gap-1">
        <span class="text-[11px] font-bold tracking-[0.1em] text-murot-primary">SELAMAT DATANG KEMBALI</span>
        <h1 class="m-0 text-[25px] font-bold">Masuk ke Murot-SCA</h1>
        <p class="m-0 mt-1 text-[13px] leading-[1.6] text-murot-muted">
          Lanjutkan mengelola ringkasan, prioritas, dan pengaturan asistenmu.
        </p>
      </div>

      <div class="flex flex-col gap-3.5">
        <label for="login-email" class="flex flex-col gap-1.5 text-[12px] font-semibold">
          Email
          <input
            id="login-email"
            type="email"
            autocomplete="email"
            aria-label="Email"
            placeholder="nama@email.com"
            class="murot-input"
            value={pageState.form.email}
            oninput={(e) => pageState.setField('email', e.currentTarget.value)}
          />
        </label>

        <label for="login-password" class="flex flex-col gap-1.5 text-[12px] font-semibold">
          Kata sandi
          <input
            id="login-password"
            type="password"
            autocomplete="current-password"
            aria-label="Kata sandi"
            placeholder="Masukkan kata sandi"
            class="murot-input"
            value={pageState.form.kataSandi}
            oninput={(e) => pageState.setField('kataSandi', e.currentTarget.value)}
          />
        </label>
      </div>

      {#if pageState.message}
        <p role="alert" class="m-0 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-murot-danger">
          {pageState.message}
        </p>
      {/if}

      <a
        href="/pairing"
        class="murot-btn murot-btn-primary murot-btn-lg w-full"
        onclick={(e) => pageState.submitMasuk(e)}
      >
        Masuk
        <span aria-hidden="true">→</span>
      </a>

      <div class="rounded-xl border border-murot-border bg-[#f7f9f8] p-3.5">
        <b class="text-[12px]">Penguji baru?</b>
        <p class="mb-2 mt-1 text-[12px] leading-[1.55] text-murot-muted">
          Baca himbauan penggunaan prototipe dan gunakan nomor WhatsApp cadangan untuk pengujian.
        </p>
        <a href="/himbauan" class="text-[12px] font-semibold text-murot-primary underline underline-offset-2">
          Baca himbauan penguji
        </a>
      </div>

      <div class="flex items-center gap-3 text-[12px] text-murot-muted">
        <span class="h-px flex-1 bg-murot-border"></span>
        Belum punya akun?
        <span class="h-px flex-1 bg-murot-border"></span>
      </div>
      <a href="/kebijakan-batasan" class="murot-btn murot-btn-secondary w-full">Daftar akun</a>
    </div>
  </section>

  <section class="hidden flex-col gap-5 lg:flex">
    <span class="inline-flex w-fit items-center gap-2 rounded-full border border-murot-border bg-white px-3 py-1.5 text-[11px] font-bold tracking-[0.08em] text-murot-primary">
      <span class="h-2 w-2 rounded-full bg-murot-primary"></span>
      ASISTEN CHAT PRIBADI
    </span>
    <h2 class="m-0 max-w-[470px] text-[40px] leading-[1.12] font-bold tracking-[-0.03em]">
      Temukan lagi hal penting di antara ramainya percakapan.
    </h2>
    <p class="m-0 max-w-[470px] text-[14px] leading-[1.75] text-murot-muted">
      Ringkasan, konteks relasi, deteksi risiko, dan draf respons berada dalam satu dashboard.
      Asisten membantu memilah; keputusan tetap di tanganmu.
    </p>
    <div class="mt-1 grid max-w-[470px] gap-3 sm:grid-cols-2">
      {#each [
        { icon: '✦', title: 'Ringkasan', body: 'Angkat informasi penting.' },
        { icon: '!', title: 'Peringatan', body: 'Tinjau risiko yang terdeteksi.' },
        { icon: '⌕', title: 'Konteks', body: 'Pahami jenis dan prioritas chat.' },
        { icon: '✓', title: 'Kendali', body: 'Tinjau draf sebelum bertindak.' },
      ] as item}
        <div class="flex items-center gap-3 rounded-xl border border-murot-border bg-white p-3.5">
          <span class="flex h-9 w-9 flex-none items-center justify-center rounded-xl bg-murot-primary-soft text-[16px] font-bold text-murot-primary">{item.icon}</span>
          <div><b class="text-[12px]">{item.title}</b><p class="mb-0 mt-0.5 text-[11px] text-murot-muted">{item.body}</p></div>
        </div>
      {/each}
    </div>
  </section>
</main>
