<script lang="ts">
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const capabilities = [
    {
      icon: '✦',
      title: 'Ringkasan yang mengangkat hal penting',
      description:
        'Kabar grup, arahan kerja, dan detail transaksi lebih mudah ditemukan tanpa harus menggulir chat satu per satu.',
      tone: 'bg-[#e6f2ec] text-murot-primary',
    },
    {
      icon: '⌕',
      title: 'Klasifikasi konteks & prioritas',
      description:
        'Kelompokkan obrolan personal, pekerjaan, spam, dan konteks lainnya sesuai aturan yang kamu tentukan.',
      tone: 'bg-[#edf3fa] text-murot-blue',
    },
    {
      icon: '!',
      title: 'Peringatan risiko lebih awal',
      description:
        'Tandai pesan mencurigakan agar bisa kamu periksa dan tindak lanjuti, bukan dibiarkan tenggelam.',
      tone: 'bg-[#fbf0e5] text-murot-orange',
    },
    {
      icon: '↗',
      title: 'Draf balasan, tetap keputusanmu',
      description:
        'AI dapat menyiapkan saran balasan berdasarkan konteks. Kamu tetap dapat meninjau dan mengubahnya.',
      tone: 'bg-[#f1ecf8] text-[#70529b]',
    },
    {
      icon: '◎',
      title: 'Pantau dan ringkas secara proaktif',
      description:
        'Asisten membantu memilah informasi saat kamu sibuk, dengan kontrol fitur yang bisa kamu atur.',
      tone: 'bg-[#e9f3f2] text-[#31746c]',
    },
    {
      icon: '⌘',
      title: 'Aturan dan privasi fleksibel',
      description:
        'Atur jenis chat, pengecualian kontak, pemrosesan media, serta preferensi AI sesuai kebutuhan.',
      tone: 'bg-[#f5f0e4] text-[#886b2a]',
    },
  ];
</script>

<svelte:head>
  <title>{data.title}</title>
  <meta
    name="description"
    content="Murot-SCA membantu memilah konteks WhatsApp, mengangkat informasi penting, mendeteksi risiko, dan menyiapkan draf balasan yang tetap kamu kendalikan."
  />
</svelte:head>

<main class="flex flex-col">
  <section class="mx-auto grid w-full max-w-[1180px] items-center gap-10 px-5 py-14 sm:px-8 sm:py-20 lg:grid-cols-[1.05fr_0.95fr] lg:gap-14 lg:py-24">
    <div class="flex flex-col items-start gap-5">
      <span class="inline-flex items-center gap-2 rounded-full border border-murot-border bg-white px-3 py-1.5 text-[11px] font-bold tracking-[0.08em] text-murot-primary">
        <span class="h-2 w-2 rounded-full bg-murot-primary"></span>
        SMART WHATSAPP ASSISTANT
      </span>
      <h1 class="m-0 max-w-[620px] text-[38px] leading-[1.12] font-bold tracking-[-0.035em] sm:text-[52px]">
        Chat pentingmu, <span class="text-murot-primary">nggak lagi tenggelam.</span>
      </h1>
      <p class="m-0 max-w-[560px] text-[15px] leading-[1.75] text-murot-muted sm:text-[16px]">
        Murot-SCA membantu memilah percakapan WhatsApp, mengangkat informasi penting, dan
        mengingatkanmu pada risiko—saat kamu tetap menjalani harimu.
      </p>
      <div class="flex flex-wrap items-center gap-3 pt-1">
        <a href="/kebijakan-batasan" class="murot-btn murot-btn-primary murot-btn-lg">
          Mulai gunakan Murot-SCA
          <span aria-hidden="true">→</span>
        </a>
        <a href="/himbauan" class="murot-btn murot-btn-secondary murot-btn-lg">
          Himbauan untuk penguji
        </a>
      </div>
      <div class="flex flex-wrap gap-x-5 gap-y-2 pt-1 text-[12px] text-murot-muted">
        <span class="inline-flex items-center gap-1.5"><b class="text-murot-primary">✓</b> Kamu tetap pegang kendali</span>
        <span class="inline-flex items-center gap-1.5"><b class="text-murot-primary">✓</b> AI dengan API key milikmu</span>
      </div>
    </div>

    <div class="relative mx-auto w-full max-w-[520px]">
      <div class="absolute -left-5 top-10 h-24 w-24 rounded-full bg-[#dcece3] blur-2xl" aria-hidden="true"></div>
      <div class="absolute -right-3 bottom-5 h-28 w-28 rounded-full bg-[#e6edf5] blur-2xl" aria-hidden="true"></div>
      <div class="relative overflow-hidden rounded-[22px] border border-murot-border bg-white p-3 shadow-[0_22px_70px_rgba(27,57,42,0.12)] sm:p-4">
        <div class="flex items-center justify-between border-b border-murot-border px-2 pb-3">
          <div class="flex items-center gap-2.5">
            <div class="flex h-9 w-9 items-center justify-center rounded-full bg-murot-primary-soft text-[16px] font-bold text-murot-primary">M</div>
            <div>
              <p class="m-0 text-[13px] font-bold">Ringkasan chat</p>
              <p class="m-0 mt-0.5 text-[11px] text-murot-muted">Contoh tampilan · Hari ini</p>
            </div>
          </div>
          <span class="rounded-full bg-murot-primary-soft px-2.5 py-1 text-[10px] font-semibold text-murot-primary">3 penting</span>
        </div>

        <div class="flex flex-col gap-2.5 py-3">
          <article class="rounded-[13px] border border-[#dce9e0] bg-[#f7fbf8] p-3">
            <div class="flex items-start gap-2.5">
              <span class="mt-0.5 flex h-7 w-7 flex-none items-center justify-center rounded-lg bg-[#e6f2ec] text-[13px] text-murot-primary">↗</span>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center justify-between gap-1">
                  <b class="text-[12px]">Tim Proyek</b>
                  <span class="text-[10px] text-murot-muted">09.42</span>
                </div>
                <p class="mb-0 mt-1 text-[11px] leading-[1.55] text-murot-ink-soft">
                  Rapat dipindah ke pukul 14.00. Dokumen final diminta sebelum makan siang.
                </p>
                <span class="mt-2 inline-flex rounded-full bg-white px-2 py-1 text-[10px] font-semibold text-murot-primary">Pekerjaan · Segera</span>
              </div>
            </div>
          </article>

          <article class="rounded-[13px] border border-[#eee2cc] bg-[#fdfaf4] p-3">
            <div class="flex items-start gap-2.5">
              <span class="mt-0.5 flex h-7 w-7 flex-none items-center justify-center rounded-lg bg-[#f8edda] text-[13px] text-murot-warn">!</span>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center justify-between gap-1">
                  <b class="text-[12px]">Nomor tidak dikenal</b>
                  <span class="text-[10px] text-murot-muted">09.18</span>
                </div>
                <p class="mb-0 mt-1 text-[11px] leading-[1.55] text-murot-ink-soft">
                  Pesan hadiah meminta kode verifikasi. Periksa dulu, jangan bagikan kode.
                </p>
                <span class="mt-2 inline-flex rounded-full bg-white px-2 py-1 text-[10px] font-semibold text-murot-warn">Perlu ditinjau</span>
              </div>
            </div>
          </article>

          <article class="rounded-[13px] border border-murot-border bg-white p-3">
            <div class="flex items-start gap-2.5">
              <span class="mt-0.5 flex h-7 w-7 flex-none items-center justify-center rounded-lg bg-[#edf3fa] text-[13px] text-murot-blue">✦</span>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center justify-between gap-1">
                  <b class="text-[12px]">Draf balasan</b>
                  <span class="text-[10px] text-murot-muted">Tersimpan untuk ditinjau</span>
                </div>
                <p class="mb-0 mt-1 text-[11px] leading-[1.55] text-murot-ink-soft">
                  “Siap, aku kirim dokumen final sebelum jam 12.”
                </p>
                <div class="mt-2 flex gap-1.5">
                  <span class="rounded-md border border-murot-border bg-white px-2 py-1 text-[10px] text-murot-muted">Edit draf</span>
                  <span class="rounded-md border border-murot-border bg-white px-2 py-1 text-[10px] text-murot-muted">Kirim sendiri</span>
                </div>
              </div>
            </div>
          </article>
        </div>
        <div class="flex items-center justify-between rounded-[10px] bg-[#f4f7f5] px-3 py-2 text-[10px] text-murot-muted">
          <span>Ilustrasi pengalaman dashboard</span>
          <span class="font-semibold text-murot-primary">Human-in-the-Loop</span>
        </div>
      </div>
    </div>
  </section>

  <section class="border-y border-murot-border bg-white">
    <div class="mx-auto grid w-full max-w-[1180px] gap-3 px-5 py-6 sm:grid-cols-3 sm:px-8">
      <div class="flex items-center gap-3 rounded-xl bg-[#f7f9f8] p-4">
        <span class="flex h-10 w-10 flex-none items-center justify-center rounded-xl bg-murot-primary-soft text-[17px] font-bold text-murot-primary">24</span>
        <div><b class="block text-[13px]">Membantu memantau</b><span class="text-[11px] text-murot-muted">Saat kamu sibuk atau beristirahat</span></div>
      </div>
      <div class="flex items-center gap-3 rounded-xl bg-[#f7f9f8] p-4">
        <span class="flex h-10 w-10 flex-none items-center justify-center rounded-xl bg-[#edf3fa] text-[18px] font-bold text-murot-blue">⌘</span>
        <div><b class="block text-[13px]">Bring Your Own Key</b><span class="text-[11px] text-murot-muted">Pakai API key AI milikmu sendiri</span></div>
      </div>
      <div class="flex items-center gap-3 rounded-xl bg-[#f7f9f8] p-4">
        <span class="flex h-10 w-10 flex-none items-center justify-center rounded-xl bg-[#f5f0e4] text-[18px] font-bold text-[#886b2a]">✓</span>
        <div><b class="block text-[13px]">Keputusan tetap milikmu</b><span class="text-[11px] text-murot-muted">Tinjau draf sebelum tindakan penting</span></div>
      </div>
    </div>
  </section>

  <section class="mx-auto w-full max-w-[1180px] px-5 py-14 sm:px-8 sm:py-20">
    <div class="mx-auto mb-8 max-w-[680px] text-center">
      <span class="text-[11px] font-bold tracking-[0.12em] text-murot-primary">LEBIH DARI AUTO-REPLY</span>
      <h2 class="mb-0 mt-2 text-[28px] leading-tight font-bold sm:text-[36px]">Bantu kamu mengelola konteks, bukan mengambil alih percakapan.</h2>
      <p class="mb-0 mt-3 text-[14px] leading-[1.7] text-murot-muted">
        Murot-SCA menghubungkan bot WhatsApp dan web dashboard agar informasi yang berguna lebih
        mudah ditindaklanjuti.
      </p>
    </div>

    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      {#each capabilities as feature (feature.title)}
        <article class="flex min-h-[178px] flex-col items-start gap-3 rounded-[14px] border border-murot-border bg-white p-5 transition duration-200 hover:-translate-y-0.5 hover:shadow-[0_12px_30px_rgba(27,57,42,0.08)]">
          <span class="flex h-10 w-10 items-center justify-center rounded-xl text-[18px] font-bold {feature.tone}">{feature.icon}</span>
          <div>
            <h3 class="m-0 text-[15px] font-bold">{feature.title}</h3>
            <p class="mb-0 mt-1.5 text-[12px] leading-[1.65] text-murot-muted">{feature.description}</p>
          </div>
        </article>
      {/each}
    </div>
  </section>

  <section class="bg-[#edf3ef]">
    <div class="mx-auto grid w-full max-w-[1180px] items-center gap-8 px-5 py-12 sm:px-8 sm:py-16 lg:grid-cols-[0.85fr_1.15fr]">
      <div>
        <span class="text-[11px] font-bold tracking-[0.12em] text-murot-primary">DIRANCANG DENGAN KENDALI MANUSIA</span>
        <h2 class="mb-0 mt-2 text-[27px] leading-tight font-bold sm:text-[34px]">AI membantu. Kamu yang memutuskan.</h2>
        <p class="mb-0 mt-3 text-[13px] leading-[1.75] text-murot-muted">
          Atur apa yang boleh diproses, kecualikan ruang obrolan, sesuaikan model dan API key, lalu
          tinjau rekomendasi sebelum mengambil tindakan.
        </p>
        <a href="/kebijakan-batasan" class="murot-btn murot-btn-primary mt-5">Pelajari kebijakan &amp; batasan</a>
      </div>
      <div class="grid gap-3 sm:grid-cols-3">
        {#each [
          { n: '01', t: 'Pilah', d: 'Klasifikasi konteks dan prioritas pesan.' },
          { n: '02', t: 'Pahami', d: 'Angkat ringkasan serta risiko untuk ditinjau.' },
          { n: '03', t: 'Putuskan', d: 'Kamu tetap menyetujui tindakan penting.' },
        ] as step}
          <div class="rounded-[14px] border border-[#d9e4dc] bg-white p-4">
            <span class="text-[11px] font-bold text-murot-primary">{step.n}</span>
            <h3 class="mb-0 mt-3 text-[15px] font-bold">{step.t}</h3>
            <p class="mb-0 mt-1.5 text-[12px] leading-[1.6] text-murot-muted">{step.d}</p>
          </div>
        {/each}
      </div>
    </div>
  </section>

  <section class="mx-auto flex w-full max-w-[1180px] flex-col items-center gap-4 px-5 py-14 text-center sm:px-8 sm:py-16">
    <h2 class="m-0 text-[26px] font-bold">Mulai dengan memahami batasannya.</h2>
    <p class="m-0 max-w-[600px] text-[13px] leading-[1.7] text-murot-muted">
      Murot-SCA saat ini adalah prototipe kompetisi. Gunakan nomor cadangan dan data simulasi saat
      menguji. Baca himbauan dan kebijakan sebelum menghubungkan WhatsApp.
    </p>
    <div class="flex flex-wrap justify-center gap-2">
      <a href="/himbauan" class="murot-btn murot-btn-secondary">Baca himbauan penguji</a>
      <a href="/kebijakan-batasan" class="murot-btn murot-btn-primary">Lanjut ke pendaftaran</a>
    </div>
  </section>
</main>
