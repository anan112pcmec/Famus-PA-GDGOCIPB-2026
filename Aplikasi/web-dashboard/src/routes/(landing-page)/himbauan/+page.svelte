<script lang="ts">
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const operatingPrinciples = [
    {
      title: 'Kendali pengguna',
      text: 'Murot-SCA adalah asisten pendukung berbasis Human-AI Collaboration / Human-in-the-Loop, bukan pengambil alih penuh akun atau komunikasi pribadi. Bot dan fitur dapat diaktifkan atau dinonaktifkan oleh pengguna.',
    },
    {
      title: 'Cakupan pengamatan',
      text: 'Pengamatan, klasifikasi, peringkasan, dan pengindeksan chat berjalan sesuai izin dan cakupan yang dipilih. Pengguna dapat mengecualikan kontak personal, grup, atau komunitas tertentu.',
    },
    {
      title: 'Pemrosesan media',
      text: 'Penangkapan media (.jpg, .jpeg, .png, .webp, .pdf, .ogg, .opus, .mp3, .m4a, .mp4) secara default nonaktif. Izin pemrosesan transaksi dari media (.jpg, .jpeg, .png, .webp, .pdf) perlu diaktifkan secara eksplisit di Pengaturan.',
    },
    {
      title: 'Kerahasiaan dan penarikan izin',
      text: 'Preferensi privasi dapat diubah, izin dapat dicabut, dan koneksi WhatsApp dapat diputus (Unpair) kapan saja. Data atau ruang obrolan yang dibatasi diperlakukan sesuai pilihan pengguna.',
    },
    {
      title: 'Komitmen pengelola',
      text: 'Admin dan pengelola berkomitmen untuk tidak mengintip, membuka, memantau, atau menyalahgunakan chat dan media pengguna. Pemrosesan teknis saat Pairing aktif tetap berlangsung di server prototipe untuk data yang tidak dikecualikan.',
    },
  ];

  const prototypeRisks = [
    {
      title: 'Integrasi WhatsApp belum resmi',
      points: [
        'Prototipe menggunakan pustaka open-source tidak resmi (whatsmeow), bukan API resmi Meta.',
        'Otomasi klien tidak resmi berpotensi melanggar Ketentuan Layanan WhatsApp dan menimbulkan pembatasan hingga pemblokiran akun. Pengembang tidak dapat memulihkan akun yang dibatasi.',
        'Arsitektur produksi direncanakan memiliki lapisan konektor modular untuk migrasi ke WhatsApp Cloud API / WhatsApp Business Coexistence resmi.',
      ],
    },
    {
      title: 'Privasi pihak ketiga',
      points: [
        'Persetujuan awal saat ini hanya mencakup pemilik akun yang melakukan Pairing; lawan bicara dan anggota grup pada akun uji belum memberikan persetujuan eksplisit.',
        'Ekstraksi transaksi dapat menyentuh data keuangan pribadi, sedangkan chat grup dapat memuat data anak.',
        'Aplikasi belum terdaftar sebagai PSE Lingkup Privat karena masih berupa prototipe kompetisi tertutup.',
      ],
    },
    {
      title: 'AI eksternal, Free Tier, dan usia',
      points: [
        'Pesan ambigu atau media yang diizinkan dapat dikirim ke Gemini Developer API eksternal di luar wilayah Indonesia.',
        'Pada Free Tier (termasuk BYOK Free Tier), data input dapat digunakan untuk peningkatan produk Google dan berpotensi ditinjau manusia. Rencana produksi adalah Paid Tier atau model lokal terbuka (Gemma 4).',
        'Sesuai ketentuan layanan Gemini API, fitur AI hanya diperuntukkan bagi pengguna berusia 18 tahun ke atas.',
      ],
    },
    {
      title: 'Akurasi dan keterbatasan teknis',
      points: [
        'Enkripsi End-to-End WhatsApp melindungi transmisi antarperangkat, tetapi tidak mencakup pemrosesan lanjutan di server atau layanan AI eksternal.',
        'Klasifikasi, ringkasan, deteksi ancaman, dan ekstraksi nominal bisa keliru (hallucination); jangan jadikan hasilnya satu-satunya acuan keuangan, hukum, atau keamanan.',
        'Pesan eksternal yang tidak tepercaya dapat memuat indirect prompt injection.',
        'Jika API AI gagal atau terkena batas laju, klasifikasi beralih ke filter kata kunci lokal (smart_classification) yang belum tentu memahami sarkasme, bahasa campuran, atau singkatan baru.',
      ],
    },
  ];

  const legalReferences = [
    {
      title: 'UU No. 27 Tahun 2022 tentang Pelindungan Data Pribadi (UU PDP)',
      points: [
        'Pasal 4 ayat (2): data keuangan pribadi dan data anak termasuk Data Pribadi yang bersifat spesifik.',
        'Pasal 20 ayat (1)–(2): Pengendali Data Pribadi memerlukan dasar pemrosesan yang sah, termasuk persetujuan sah secara eksplisit untuk tujuan tertentu.',
        'Pasal 21 ayat (1): informasi tentang legalitas, tujuan, jenis dan relevansi data, retensi, rincian informasi, jangka waktu pemrosesan, dan hak Subjek Data Pribadi perlu disampaikan secara jelas dan transparan sebelum pemrosesan.',
        'Pasal 5–10 mengatur hak atas informasi, perbaikan data, akses dan salinan, pengakhiran pemrosesan/penghapusan, penarikan persetujuan, serta keberatan atas keputusan otomatis termasuk pemrofilan.',
        'Catatan kepatuhan prototipe: pengecualian Pasal 2 ayat (2) hanya berlaku bagi pemrosesan pribadi/rumah tangga oleh orang perseorangan.',
      ],
    },
    {
      title: 'PP No. 33 Tahun 2026 tentang Peraturan Pelaksanaan UU PDP',
      points: [
        'Dalam materi proyek ini dicatat diundangkan 16 Juli 2026 dan mulai berlaku 16 Januari 2027 (Pasal 225).',
        'Materi tersebut merinci prosedur perekaman pemrosesan, penarikan persetujuan, keberatan atas pemrosesan otomatis dengan bantuan manusia, DPIA untuk sistem berisiko tinggi termasuk AI/ML, perjanjian prosesor, serta penilaian risiko dan pemberitahuan transfer lintas batas (Pasal 162–164).',
        'Materi tersebut juga mencatat tenggat 3×24 jam untuk berbagai layanan hak subjek data dan notifikasi kegagalan pelindungan data.',
      ],
    },
    {
      title: 'UU ITE, KUHP Baru, dan perubahan terkait',
      points: [
        'UU ITE sebagaimana terakhir diubah dengan UU No. 1 Tahun 2024 dan KUHP Baru (UU No. 1 Tahun 2023) mengatur pemanfaatan informasi/transaksi elektronik serta kerahasiaan informasi elektronik.',
        'Materi proyek ini merujuk berlakunya UU No. 1 Tahun 2023 pada 2 Januari 2026 dan penyesuaiannya melalui UU No. 1 Tahun 2026; larangan akses ilegal dan intersepsi dirujuk pada Pasal 332 dan Pasal 258 UU No. 1 Tahun 2023.',
      ],
    },
    {
      title: 'PP No. 71 Tahun 2019 tentang Penyelenggaraan Sistem dan Transaksi Elektronik',
      points: [
        'Dalam materi proyek, PP PSTE dicatat masih berlaku berdampingan dengan UU PDP dan PP 33/2026.',
        'Pasal 14 memuat prinsip pelindungan data pribadi, termasuk pengumpulan terbatas dan spesifik dengan persetujuan, keamanan dari akses/pengungkapan tidak sah, pemberitahuan kegagalan pelindungan, dan penghapusan data.',
      ],
    },
  ];
</script>

<svelte:head>
  <title>{data.title}</title>
  <meta
    name="description"
    content="Himbauan, batasan sistem, dan transparansi risiko prototipe Murot-SCA untuk juri dan penguji."
  />
</svelte:head>

<main
  class="mx-auto box-border flex w-full max-w-[980px] flex-col gap-6 px-5 py-8 sm:px-8 sm:py-12"
>
  <header class="flex flex-col gap-4">
    <span
      class="inline-flex w-fit items-center gap-2 rounded-full border border-[#ead9b5] bg-[#fbf4e7] px-3 py-1.5 text-[11px] font-bold tracking-[0.08em] text-[#805500]"
    >
      <span aria-hidden="true">!</span>
      INFORMASI PENTING UNTUK JURI &amp; PENGUJI
    </span>
    <h1
      class="m-0 max-w-[800px] text-[34px] leading-[1.14] font-bold tracking-[-0.025em] sm:text-[44px]"
    >
      Himbauan penggunaan <span class="text-murot-primary">Murot-SCA</span>
    </h1>
    <p class="m-0 max-w-[780px] text-[14px] leading-[1.75] text-murot-muted sm:text-[15px]">
      Baca informasi prototipe, cara uji yang disarankan, batas izin, risiko teknis, dan landasan
      regulasi sebelum menghubungkan akun WhatsApp.
    </p>
  </header>

  <section
    class="rounded-[18px] border border-[#ead9b5] bg-[#fffaf0] p-5 sm:p-7"
    aria-labelledby="uji-aman"
  >
    <div class="flex items-start gap-3">
      <span
        class="flex h-10 w-10 flex-none items-center justify-center rounded-xl bg-[#f7edda] text-[18px] font-bold text-[#805500]"
        aria-hidden="true"
      >
        !
      </span>
      <div>
        <span class="text-[11px] font-bold tracking-[0.08em] text-[#805500]">ANJURAN UTAMA</span>
        <h2 id="uji-aman" class="mb-0 mt-1 text-[20px] font-bold">
          Ini prototipe kompetisi, bukan produk siap rilis.
        </h2>
        <p class="mb-0 mt-2 text-[13px] leading-[1.7] text-murot-ink-soft">
          Murot-SCA (Mulet Rorotan Smart Chatting Assistant) mendemonstrasikan konsep Smart Chatting
          Assistant berbasis Hybrid Intelligence (filter lokal Go + AI Gemini/Gemma). Sistem ini
          tidak bertujuan mengambil, mengumpulkan, atau mengeksploitasi privasi pengguna maupun
          pihak ketiga.
        </p>
      </div>
    </div>

    <ol
      class="mb-0 mt-5 grid gap-4 pl-5 text-[13px] leading-[1.65] text-murot-ink-soft sm:grid-cols-3"
    >
      <li class="border-t border-[#ead9b5] pt-3">
        <b class="block text-murot-ink">Gunakan nomor cadangan</b>
        <span>
          Jangan gunakan nomor utama, nomor kerja, atau nomor pribadi yang menyimpan chat sensitif.
        </span>
      </li>
      <li class="border-t border-[#ead9b5] pt-3">
        <b class="block text-murot-ink">Gunakan data simulasi</b>
        <span>
          Uji klasifikasi, ringkasan, AI, dan ekstraksi keuangan dengan pesan serta bukti transfer
          fiktif.
        </span>
      </li>
      <li class="border-t border-[#ead9b5] pt-3">
        <b class="block text-murot-ink">Unpair setelah pengujian</b>
        <span>
          Putuskan sesi perangkat tertaut dan hapus data uji dari server prototipe setelah selesai.
        </span>
      </li>
    </ol>
  </section>

  <section class="flex flex-col gap-3" aria-labelledby="izin-operasional">
    <div>
      <span class="text-[11px] font-bold tracking-[0.1em] text-murot-primary">
        TRANSPARANSI &amp; KENDALI
      </span>
      <h2 id="izin-operasional" class="mb-0 mt-1 text-[22px] font-bold">
        Batasan dan perizinan operasional
      </h2>
      <p class="mb-0 mt-1 text-[13px] leading-[1.65] text-murot-muted">
        Murot-SCA tidak otomatis menguasai, menyadap, atau mengaudit seluruh WhatsApp. Cakupan
        pemrosesan bergantung pada izin dan pengaturan pengguna.
      </p>
    </div>
    <div class="grid gap-x-8 sm:grid-cols-2">
      {#each operatingPrinciples as principle, index (principle.title)}
        <article class="flex gap-3 border-t border-murot-border py-4">
          <span class="mt-0.5 flex-none text-[11px] font-bold text-murot-primary">
            {String(index + 1).padStart(2, '0')}
          </span>
          <div>
            <h3 class="m-0 text-[14px] font-bold">{principle.title}</h3>
            <p class="mb-0 mt-1.5 text-[12px] leading-[1.65] text-murot-muted">{principle.text}</p>
          </div>
        </article>
      {/each}
    </div>
  </section>

  <section class="flex flex-col gap-3" aria-labelledby="risiko-prototipe">
    <div>
      <span class="text-[11px] font-bold tracking-[0.1em] text-murot-danger">
        WAJIB DIKETAHUI PENGUJI
      </span>
      <h2 id="risiko-prototipe" class="mb-0 mt-1 text-[22px] font-bold">
        Transparansi kelemahan &amp; risiko prototipe
      </h2>
    </div>
    {#each prototypeRisks as risk, index (risk.title)}
      <article class="border-t border-murot-border py-4 sm:py-5">
        <div class="flex items-center gap-2.5">
          <span class="flex-none text-[11px] font-bold text-murot-danger">
            {String(index + 1).padStart(2, '0')}
          </span>
          <h3 class="m-0 text-[14px] font-bold">{risk.title}</h3>
        </div>
        <ul
          class="mb-0 mt-3 flex flex-col gap-2 pl-5 text-[12px] leading-[1.65] text-murot-ink-soft"
        >
          {#each risk.points as point (point)}
            <li>{point}</li>
          {/each}
        </ul>
      </article>
    {/each}
  </section>

  <section class="flex flex-col gap-3" aria-labelledby="landasan-hukum">
    <div>
      <span class="text-[11px] font-bold tracking-[0.1em] text-murot-primary">
        RUJUKAN DALAM MATERI PROYEK
      </span>
      <h2 id="landasan-hukum" class="mb-0 mt-1 text-[22px] font-bold">Landasan regulasi terkait</h2>
      <p class="mb-0 mt-1 text-[12px] leading-[1.65] text-murot-muted">
        Ringkasan berikut disediakan sebagai konteks transparansi prototipe, bukan nasihat hukum
        resmi atau mengikat.
      </p>
    </div>
    {#each legalReferences as reference (reference.title)}
      <article class="border-t border-murot-border py-4 sm:py-5">
        <h3 class="m-0 text-[14px] font-bold">{reference.title}</h3>
        <ul
          class="mb-0 mt-2.5 flex flex-col gap-2 pl-5 text-[12px] leading-[1.65] text-murot-muted"
        >
          {#each reference.points as point (point)}
            <li>{point}</li>
          {/each}
        </ul>
      </article>
    {/each}
    <p class="m-0 border-l-2 border-murot-primary pl-3 text-[11px] leading-[1.65] text-murot-muted">
      Catatan: rujukan pasal di halaman ini mengikuti materi proyek yang diberikan dan merupakan
      landasan regulasi umum terkait pelindungan data pribadi, informasi elektronik, dan privasi di
      Indonesia. Informasi ini bukan nasihat hukum resmi atau mengikat.
    </p>
  </section>

  <footer
    class="flex flex-col items-start justify-between gap-4 border-t border-murot-border pt-5 sm:flex-row sm:items-center sm:pt-6"
  >
    <div>
      <h2 class="m-0 text-[17px] font-bold">
        Terima kasih telah menguji dengan bertanggung jawab.
      </h2>
      <p class="mb-0 mt-1.5 text-[12px] leading-[1.6] text-murot-muted">
        Sebelum mendaftar, lanjutkan membaca kebijakan &amp; batasan sistem.
      </p>
    </div>
    <div class="flex flex-wrap gap-2">
      <a href="/" class="murot-btn murot-btn-secondary">Kembali ke beranda</a>
      <a href="/kebijakan-batasan" class="murot-btn murot-btn-primary">Baca kebijakan</a>
    </div>
  </footer>
</main>
