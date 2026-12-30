<script lang="ts">
  import type { PageProps } from './$types';
  import { KebijakanPageState } from './state.svelte';

  let { data }: PageProps = $props();
  const pageState = new KebijakanPageState();
</script>

<svelte:head>
  <title>{data.title}</title>
</svelte:head>

<div class="mx-auto box-border flex w-full max-w-[800px] flex-col gap-3.5 px-5 pt-10 pb-14">
  <div class="flex flex-col gap-2">
    <span class="text-[12px] font-bold tracking-[0.04em] text-murot-primary">
      LANGKAH SEBELUM DAFTAR
    </span>
    <h1 class="m-0 text-[34px] leading-[1.2] font-bold">Kebijakan &amp; batasan sistem</h1>
    <p class="m-0 text-[15px] leading-[1.6] text-murot-muted">
      Murot-SCA tidak otomatis menguasai, menyadap, atau mengaudit seluruh chat WhatsApp kamu. Kamu
      yang memegang kendali atas apa yang boleh diproses, diringkas, diindeks, atau dijalankan.
    </p>
  </div>

  <div class="flex gap-3 rounded-xl border border-murot-border-soft bg-murot-primary-tint p-4">
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      stroke="#17694a"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
      class="mt-px flex-none"
      aria-hidden="true"
    >
      <path d="M12 3l8 3v6c0 4.5-3.2 8-8 9-4.8-1-8-4.5-8-9V6l8-3z"></path>
      <path d="M9 12l2 2 4-4"></path>
    </svg>
    <div class="flex flex-col gap-1">
      <b class="text-[14px] font-bold text-murot-primary-dark">Komitmen anti-intip</b>
      <span class="text-[13px] leading-[1.6] text-murot-ink-shield">
        Admin dan pengelola Murot-SCA tidak akan mengintip, membaca, mengakses manual, atau
        menyalahgunakan isi chat maupun file media siapa pun. Pengecualian hanya untuk situasi
        sangat terbatas dengan izin eksplisitmu atau kewajiban hukum yang berlaku.
      </span>
    </div>
  </div>

  <h2 class="mt-1.5 mb-0 text-[16px] font-bold">Yang bisa kamu atur sendiri</h2>
  <div class="grid grid-cols-4 gap-2.5">
    {#each pageState.controls as control (control.title)}
      <div class="flex flex-col gap-1 rounded-[10px] border border-murot-border bg-white p-3">
        <b class="text-[13px] font-bold">{control.title}</b>
        <span class="text-[12px] leading-[1.5] text-murot-muted">{control.description}</span>
      </div>
    {/each}
  </div>

  <h2 class="mt-1.5 mb-0 text-[16px] font-bold">Pasal perizinan &amp; batasan operasional</h2>
  {#each pageState.pasalList as pasal (pasal.number)}
    <div
      class="flex min-w-0 flex-col gap-2.5 rounded-xl border border-murot-border bg-white p-[18px]"
    >
      <div class="flex items-center gap-2.5">
        <span
          class="whitespace-nowrap rounded-full bg-murot-primary-tint px-2.5 py-1 text-[12px] font-bold text-murot-primary"
        >
          {pasal.number}
        </span>
        <b class="text-[15px] font-bold">{pasal.title}</b>
      </div>
      <ol class="m-0 list-decimal pl-[18px] text-[13px] leading-[1.6] text-murot-ink-soft">
        {#each pasal.points as point (point)}
          <li class="mb-1.5">{point}</li>
        {/each}
      </ol>
      <div class="mt-0.5 border-t border-dashed border-murot-border-dashed pt-2.5">
        <span class="text-[11px] font-bold tracking-[0.04em] text-murot-primary">
          DASAR HUKUM
        </span>
        <ul class="mt-1.5 mb-0 list-disc pl-[18px] text-[12px] leading-[1.55] text-murot-muted">
          {#each pasal.legalRefs as ref (ref.label)}
            <li class="mb-[3px]">
              <b class="font-semibold">{ref.label}</b>: {ref.detail}
            </li>
          {/each}
        </ul>
      </div>
    </div>
  {/each}

  <p class="m-0 text-[12px] leading-[1.6] text-murot-muted">
    Catatan hukum: rujukan dasar hukum pada tiap pasal di atas adalah landasan regulasi umum soal
    perlindungan data pribadi, informasi elektronik, dan privasi di Indonesia untuk konteks
    kepatuhan perizinan aplikasi. Ini bukan nasihat hukum resmi atau mengikat.
  </p>

  <div
    class="flex items-center justify-between gap-5 rounded-xl border border-murot-border bg-white px-6 py-4"
  >
    <label
      for="ag"
      class="flex flex-1 cursor-pointer items-start gap-2.5 text-[13px] leading-[1.5] text-murot-ink"
    >
      <input
        type="checkbox"
        id="ag"
        class="peer pointer-events-none absolute opacity-0"
        checked={pageState.view.agreed}
        onchange={(e) => pageState.setAgreed((e.currentTarget as HTMLInputElement).checked)}
      />
      <span
        class="mt-px box-border flex h-5 w-5 flex-none items-center justify-center rounded-[6px] border-[1.5px] peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-murot-primary {pageState
          .view.agreed
          ? 'border-murot-primary bg-murot-primary'
          : 'border-murot-checkbox bg-white'}"
      >
        {#if pageState.view.agreed}
          <svg
            width="12"
            height="12"
            viewBox="0 0 12 12"
            fill="none"
            stroke="#ffffff"
            stroke-width="2.2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <path d="M2.5 6.2 5 8.7 9.5 3.5"></path>
          </svg>
        {/if}
      </span>
      <span>Saya sudah membaca dan menyetujui kebijakan, batasan, dan perizinan Murot-SCA.</span>
    </label>

    <div class="flex flex-none gap-2">
      <a href="/" class="murot-btn murot-btn-secondary murot-btn-lg">Kembali</a>
      <span
        class="flex {pageState.canProceed
          ? 'pointer-events-auto opacity-100'
          : 'pointer-events-none opacity-40'}"
      >
        <a
          href="/daftar"
          class="murot-btn murot-btn-primary murot-btn-lg"
          aria-disabled={!pageState.canProceed}
          tabindex={pageState.canProceed ? 0 : -1}
        >
          Setuju &amp; lanjut daftar
        </a>
      </span>
    </div>
  </div>
</div>
