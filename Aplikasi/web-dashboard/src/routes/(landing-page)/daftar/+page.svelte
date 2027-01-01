<script lang="ts">
  import type { PageProps } from './$types';
  import { DaftarPageState } from './state.svelte';

  let { data }: PageProps = $props();
  const pageState = new DaftarPageState();
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<main
  class="mx-auto grid min-h-[calc(100vh-74px)] w-full max-w-[1080px] flex-1 items-center gap-8 px-5 py-8 sm:px-8 lg:grid-cols-[1fr_0.85fr] lg:gap-16 lg:py-12"
>
  <section class="hidden flex-col gap-5 lg:flex">
    <span
      class="inline-flex w-fit items-center gap-2 text-[11px] font-bold tracking-[0.12em] text-murot-primary"
    >
      <span class="h-1.5 w-1.5 rounded-full bg-murot-primary"></span>
      MULAI DENGAN KENDALI DI TANGANMU
    </span>
    <h1 class="m-0 max-w-[480px] text-[42px] leading-[1.1] font-bold tracking-[-0.03em]">
      Buat akun untuk mengelola <span class="text-murot-primary">chat dengan lebih terarah.</span>
    </h1>
    <p class="m-0 max-w-[480px] text-[14px] leading-[1.75] text-murot-muted">
      Satu dashboard untuk melihat ringkasan, prioritas, risiko, dan draf balasan yang tetap kamu
      tinjau sendiri.
    </p>
    <div class="mt-2 flex max-w-[460px] flex-col border-l border-murot-border pl-4">
      {#each [{ n: '01', t: 'Buat akun', d: 'Daftarkan profil untuk dashboard Murot-SCA.' }, { n: '02', t: 'Atur kredensial & preferensi', d: 'Gunakan API key AI milikmu dan tentukan batas pemrosesan.' }, { n: '03', t: 'Hubungkan nomor uji', d: 'Gunakan nomor WhatsApp cadangan untuk prototipe.' }] as step}
        <div class="flex items-start gap-3 border-b border-murot-border py-3 last:border-b-0">
          <span class="mt-0.5 text-[11px] font-bold text-murot-primary">{step.n}</span>
          <div>
            <b class="text-[13px]">{step.t}</b>
            <p class="mb-0 mt-1 text-[12px] leading-[1.5] text-murot-muted">{step.d}</p>
          </div>
        </div>
      {/each}
    </div>
    <a
      href="/himbauan"
      class="mt-1 inline-flex w-fit items-center gap-2 text-[12px] font-semibold text-murot-primary no-underline hover:underline"
    >
      Baca himbauan penting untuk penguji <span aria-hidden="true">→</span>
    </a>
  </section>

  <section class="mx-auto box-border w-full max-w-[440px]">
    <div
      class="flex flex-col gap-5 rounded-[14px] border border-murot-border bg-white p-5 shadow-[0_8px_28px_rgba(27,57,42,0.045)] sm:p-7"
    >
      <div class="flex flex-col gap-1">
        <span class="text-[11px] font-bold tracking-[0.1em] text-murot-primary">
          BUAT AKUN BARU
        </span>
        <h2 class="m-0 text-[25px] font-bold">Daftar akun</h2>
        <p class="m-0 mt-1 text-[13px] leading-[1.6] text-murot-muted">
          Isi data di bawah untuk memulai. Pastikan memakai informasi yang dapat kamu akses.
        </p>
      </div>

      <div class="flex flex-col gap-3.5">
        <label for="register-name" class="flex flex-col gap-1.5 text-[12px] font-semibold">
          Nama <span class="font-normal text-murot-muted">Opsional</span>
          <input
            id="register-name"
            type="text"
            autocomplete="name"
            aria-label="Nama"
            placeholder="Nama yang ingin ditampilkan"
            class="murot-input"
            value={pageState.form.nama}
            oninput={(e) => pageState.setField('nama', e.currentTarget.value)}
          />
        </label>

        <label for="register-email" class="flex flex-col gap-1.5 text-[12px] font-semibold">
          Email
          <input
            id="register-email"
            type="email"
            autocomplete="email"
            aria-label="Email"
            placeholder="nama@email.com"
            class="murot-input"
            value={pageState.form.email}
            oninput={(e) => pageState.setField('email', e.currentTarget.value)}
          />
        </label>

        <label for="register-phone" class="flex flex-col gap-1.5 text-[12px] font-semibold">
          Nomor WhatsApp <span class="font-normal text-murot-muted">Opsional</span>
          <input
            id="register-phone"
            type="tel"
            autocomplete="tel"
            aria-label="Nomor WhatsApp"
            placeholder="Contoh: 08xxxxxxxxxx"
            class="murot-input"
            value={pageState.form.nomorWhatsApp}
            oninput={(e) => pageState.setField('nomorWhatsApp', e.currentTarget.value)}
          />
        </label>

        <label for="register-password" class="flex flex-col gap-1.5 text-[12px] font-semibold">
          Kata sandi
          <input
            id="register-password"
            type="password"
            autocomplete="new-password"
            aria-label="Kata sandi"
            placeholder="Buat kata sandi"
            class="murot-input"
            value={pageState.form.kataSandi}
            oninput={(e) => pageState.setField('kataSandi', e.currentTarget.value)}
          />
        </label>
      </div>

      {#if pageState.message}
        <p
          role="alert"
          class="m-0 rounded-lg border border-red-200 bg-red-50 px-3 py-2.5 text-[13px] text-murot-danger"
        >
          {pageState.message}
        </p>
      {/if}

      <a
        href="/masuk"
        class="murot-btn murot-btn-primary murot-btn-lg w-full"
        onclick={(e) => pageState.submitDaftar(e)}
      >
        Buat akun
        <span aria-hidden="true">→</span>
      </a>
      <p class="m-0 text-center text-[12px] leading-[1.6] text-murot-muted">
        Dengan mendaftar, kamu telah membaca dan menyetujui
        <a
          href="/kebijakan-batasan"
          class="font-semibold text-murot-primary underline underline-offset-2"
        >
          kebijakan &amp; batasan sistem
        </a>.
      </p>

      <div class="flex items-center gap-3 text-[12px] text-murot-muted">
        <span class="h-px flex-1 bg-murot-border"></span>
        Sudah punya akun?
        <span class="h-px flex-1 bg-murot-border"></span>
      </div>
      <a href="/masuk" class="murot-btn murot-btn-secondary w-full">Masuk</a>
      <a
        href="/himbauan"
        class="text-center text-[12px] font-medium text-murot-muted underline underline-offset-2"
      >
        Baca himbauan untuk penguji
      </a>
    </div>
  </section>
</main>
