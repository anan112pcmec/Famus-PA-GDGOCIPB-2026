<div align="center">

<!--
  ASSETS MASKOT (Taruh potongan pose maskot transparan/PNG di folder assets/)
  1. assets/mascot-wave.png     -> Pose melambai sambil pegang HP (hero)
  2. assets/mascot-confused.png -> Pose bingung / kewalahan tumpukan chat
  3. assets/mascot-thumbsup.png -> Pose jempol & wink (solusi)
  4. assets/mascot-shield.png   -> Pose siaga / perisai (keamanan & batasan)
  5. assets/mascot-detective.png-> Pose detektif / kacamata (Chat Weight & filter)
-->

<img src="./assets/mascot-wave.png" alt="MUROT-SCA Mascot Wave" width="160" />

# MUROT-SCA
### *Mulet Rorotan Smart Chatting Assistant*

**Kelola WhatsApp lebih cerdas, lebih aman, lebih terarah.**

![Status](https://img.shields.io/badge/Status-Prototipe%20Kompetisi%20(PoC)-A3E635?style=for-the-badge&labelColor=111827)
![Konsep](https://img.shields.io/badge/Konsep-Human--AI%20Collaboration-84CC16?style=for-the-badge&labelColor=111827)
![Skema AI](https://img.shields.io/badge/Skema-BYOK%20(Bring%20Your%20Own%20Key)-16A34A?style=for-the-badge&labelColor=111827)
![Platform](https://img.shields.io/badge/Fokus-WhatsApp%20%2B%20Web%20Dashboard-22C55E?style=for-the-badge&labelColor=111827)

<br />

*Asisten pribadi cerdas berbasis **AI Agent** dan **Web Dashboard** interaktif yang menyaring, meringkas, dan menganalisis bobot percakapan WhatsApp 24/7 — tanpa pernah mengambil alih kendali penuh dari manusia.*

</div>

---

> ### ⚠️ Imbauan Penting untuk Juri & Penguji
> **MUROT-SCA** pada tahap ini adalah **Prototipe Kompetisi (*Proof of Concept*)**, bukan produk komersial siap rilis.
>
> 1. **Gunakan Nomor WhatsApp Kosong / Baru / Cadangan** — jangan gunakan nomor utama, kerja, atau pribadi yang berisi chat sensitif.
> 2. **Gunakan Data Simulasi (*Dummy*)** — uji klasifikasi, ringkasan, dan ekstraksi transaksi memakai pesan & bukti transfer fiktif.
> 3. **Segera `Unpair` Setelah Selesai** — putus sesi perangkat tertaut di dashboard agar data uji dihapus dari server prototipe.

---

## 😵 Latar Masalah: Kenapa Kita Butuh MUROT-SCA?

<table>
  <tr>
    <td width="28%" align="center">
      <img src="./assets/mascot-confused.png" alt="Mascot Kewalahan Chat" width="150" /><br />
      <sub><i>"Chat penting ketimbun lagi..."</i></sub>
    </td>
    <td width="72%">
      Di Indonesia, WhatsApp dipakai setiap hari untuk segalanya: teman, pasangan, keluarga, rekan kerja, hingga jual beli. Masalahnya, volume pesan yang masuk tidak pernah berhenti:
      <br /><br />
      • <b>Chat penting tenggelam</b> — kabar penting di grup, arahan kerja, info pembayaran, hingga peringatan pesan mencurigakan tertutup obrolan lain.<br />
      • <b>Manusia punya batas waktu</b> — bekerja, kuliah, makan, dan tidur membuat kita tidak mungkin memantau WhatsApp 24 jam penuh.<br />
      • <b>Pencarian manual & <i>auto-reply</i> biasa tidak cukup</b> — mencari chat lama butuh kata kunci yang sering terlupakan, sedangkan <i>auto-reply</i> kaku berisiko asal membalas chat sensitif tanpa persetujuan kita.
    </td>
  </tr>
</table>

---

## ✨ Solusi: Human-AI Collaboration + BYOK

<table>
  <tr>
    <td width="72%">
      Alih-alih menggantikan manusia dengan bot kaku, <b>MUROT-SCA</b> menjembatani WhatsApp dengan <b>Web Dashboard interaktif</b>.
      <br /><br />
      AI bekerja secara proaktif di latar belakang selama <b>24/7</b> untuk menyaring, mengelompokkan, dan menyiapkan informasi penting — sementara <b>keputusan krusial tetap sepenuhnya berada di tangan pengguna</b> (<i>Human-in-the-Loop</i>).
      <br /><br />
      Dengan skema <b>BYOK (<i>Bring Your Own Key</i>)</b>, kunci API AI dimiliki, diatur, dan dikendalikan sendiri oleh pengguna.
    </td>
    <td width="28%" align="center">
      <img src="./assets/mascot-thumbsup.png" alt="Mascot Thumbs Up" width="150" /><br />
      <sub><i>"AI bantu pilah, kamu yang putuskan!"</i></sub>
    </td>
  </tr>
</table>

---

## 🚀 6 Pilar Utama Fitur

| Pilar | Fokus | Manfaat Langsung |
| :--- | :--- | :--- |
| **1. Pemantauan & Klasifikasi Proaktif (24/7)** | Jenis hubungan, obrolan & urgensi | Menyaring pesan masuk dari personal, grup, dan komunitas saat kamu sedang beraktivitas maupun beristirahat. |
| **2. Peringkasan & Pencarian Cepat** | Info penting yang tenggelam | Mengangkat kabar grup, arahan kerja, atau detail transaksi ke dalam ringkasan dan pencarian cepat di Web Dashboard. |
| **3. Deteksi Risiko & Keamanan** | Spam, penipuan & ancaman | Menandai pesan mencurigakan sejak dini agar bisa segera ditindaklanjuti atau dilaporkan. |
| **4. Draf Balasan (*Human-in-the-Loop*)** | Kendali komunikasi | Menyiapkan rekomendasi balasan sesuai konteks & persona dengan persetujuan akhir di tangan manusia. |
| **5. Batasan & Pengaturan Fleksibel** | Privasi & BYOK | Bebas mematikan sistem kapan saja, mengecualikan chat/grup/komunitas tertentu, mengatur izin media/transaksi, dan mengelola API Key sendiri. |
| **6. Chat Weight Analyzer** | Bobot prioritas | Menilai tingkat kepentingan percakapan sehingga kamu langsung tahu mana chat yang krusial dan mana yang bisa ditunda. |

---

## 🔄 Cara Kerja Singkat

```text
  [ WhatsApp ]  --->  [ Filter & AI Agent 24/7 ]  --->  [ Web Dashboard Interaktif ]
   Pesan masuk         Klasifikasi, Bobot Chat,          Ringkasan, Cari Cepat,
   (sesuai izin)       Deteksi Risiko & Draf             & Kendali Human-in-the-Loop
```

---

## 🛡️ Batasan Sistem & Perizinan Operasional

<table>
  <tr>
    <td width="26%" align="center">
      <img src="./assets/mascot-shield.png" alt="Mascot Perisai Privasi" width="140" /><br />
      <sub><i>"Kendali penuh di tanganmu."</i></sub>
    </td>
    <td width="74%">
      <b>MUROT-SCA</b> tidak serta-merta menguasai, menyadap, atau mengaudit seluruh chatting WhatsApp pengguna. Pengelola/admin berkomitmen penuh untuk <b>tidak mengintip, membaca, mengakses manual, atau menyalahgunakan</b> isi chatting maupun file media pengguna (kecuali atas izin eksplisit pengguna atau kewajiban hukum yang berlaku).
    </td>
  </tr>
</table>

* **Pasal 1 — Non-Dominasi & Kendali Pengguna:** Sistem beroperasi sebagai pendukung kolaborasi manusia–AI (*Human-in-the-Loop*); bot dan fitur dapat diaktifkan/dinonaktifkan kapan saja.
* **Pasal 2 — Perizinan Chatting & Pengecualian:** Pengamatan, klasifikasi, peringkasan, dan pengindeksan hanya berjalan sesuai cakupan izin. Pengguna bebas mengecualikan kontak, grup, atau komunitas tertentu. *(Catatan: tahap prototipe masih bersifat opt-out manual; peta jalan produksi akan diubah menjadi strict opt-in / whitelist).*
* **Pasal 3 — Perizinan Media & Transaksi Keuangan:** Secara *default*, penangkapan media (`.jpg`, `.jpeg`, `.png`, `.webp`, `.pdf`, `.ogg`, `.opus`, `.mp3`, `.m4a`, `.mp4`) bernilai **nonaktif**. Pengolahan data pengeluaran/pemasukan dari file transaksi (`.jpg`, `.jpeg`, `.png`, `.webp`, `.pdf`) tidak berjalan tanpa izin eksplisit transaksi **dan** izin media yang aktif.
* **Pasal 4 — Kerahasiaan & Hak Penarikan Izin:** Data yang dibatasi tidak dialihkan di luar batas izin pengguna. Preferensi dan koneksi (`Unpair`) dapat dicabut kapan saja.
* **Pasal 5 — Komitmen Non-Intervensi Admin:** Pemeliharaan infrastruktur tidak menjadikan percakapan/media pengguna sebagai objek pengintipan. *(Secara teknis, saat Pairing aktif server prototipe tetap memproses data yang tidak dikecualikan agar fitur indeks, ringkasan, dan AI dapat berjalan).*

---

## 🔍 Transparansi Kelemahan & Risiko Prototipe

<details>
<summary><b>Klik untuk membuka rincian lengkap keterbatasan teknis, platform & privasi</b></summary>
<br />

1. **Risiko Platform WhatsApp / Meta (Klien Tidak Resmi):**
   Prototipe menggunakan pustaka sumber terbuka tidak resmi (`whatsmeow`), bukan API resmi Meta. Hal ini berpotensi melanggar Ketentuan Layanan WhatsApp dan berisiko memicu pembatasan (*restricted*) hingga pemblokiran akun sementara maupun permanen tanpa kemampuan pemulihan dari pengembang. Pada peta jalan produksi pasca-kompetisi, konektor dirancang modular untuk bermigrasi ke **WhatsApp Cloud API / WhatsApp Business Coexistence**.
2. **Keterbatasan Privasi Pihak Ketiga:**
   Persetujuan awal aplikasi saat ini baru mencakup pemilik akun yang melakukan *Pairing*. Lawan bicara maupun anggota grup belum menerima pemberitahuan atau memberikan persetujuan eksplisit. Ekstraksi transaksi menyentuh data keuangan pribadi (data spesifik dalam UU PDP), dan chat grup berpotensi memuat data anak. Prototipe ini belum terdaftar sebagai PSE Lingkup Privat.
3. **Pemrosesan AI Eksternal, *Free Tier* & Batas Usia:**
   Pesan ambigu atau media yang lolos izin diteruskan ke API AI eksternal (Gemini Developer API) di luar wilayah Indonesia. Jika menggunakan *Free Tier* (termasuk BYOK *Free Tier*), data input dapat dipakai untuk peningkatan produk Google dan berpotensi ditinjau manusia. Versi produksi dirancang menggunakan *Paid Tier* atau model lokal terbuka (`Gemma 4`). Fitur AI hanya diperuntukkan bagi pengguna berusia **18 tahun ke atas**.
4. **Keterbatasan Teknis & Akurasi AI:**
   * Enkripsi *End-to-End* (E2EE) WhatsApp hanya melindungi transmisi antar-perangkat WhatsApp dan tidak mencakup pemrosesan lanjutan di server maupun layanan AI eksternal.
   * Hasil klasifikasi, ringkasan, label ancaman, maupun ekstraksi nominal transaksi rentan mengalami kesalahan (*hallucination*) dan tidak boleh dijadikan satu-satunya acuan keuangan, hukum, atau keamanan.
   * Sistem rentan terhadap *Indirect Prompt Injection* dari pesan eksternal.
   * Saat API AI gagal atau terkena batas laju, klasifikasi beralih ke filter kata kunci lokal yang belum memahami sarkasme, bahasa campuran, atau singkatan baru secara sempurna.

</details>

---

## ⚖️ Rujukan Landasan Hukum (Indonesia)

> *Catatan: Rujukan berikut merupakan landasan regulasi umum untuk konteks transparansi prototipe, bukan nasihat hukum resmi atau mengikat.*

* **UU No. 27 Tahun 2022 (UU PDP):** Pasal 4 ayat (2) (data keuangan pribadi & anak sebagai data spesifik), Pasal 20 ayat (1)–(2) (dasar pemrosesan & persetujuan eksplisit), Pasal 21 ayat (1) (transparansi informasi), serta Pasal 5, 6, 7, 8, 9, dan 10 ayat (1) (hak subjek data pribadi termasuk kejelasan informasi, perbaikan, akses/salinan, penghapusan, penarikan persetujuan, dan keberatan atas keputusan otomatis).
* **PP No. 33 Tahun 2026 (Peraturan Pelaksanaan UU PDP):** Diundangkan 16 Juli 2026 dan berlaku 16 Januari 2027 (Pasal 225). Mengatur perekaman pemrosesan, penarikan persetujuan, keberatan pemrosesan otomatis dengan bantuan manusia, penilaian dampak (DPIA) untuk AI/ML, klausul wajib prosesor, penilaian risiko & pemberitahuan transfer data lintas batas (Pasal 162–164), serta tenggat 3×24 jam.
* **UU ITE (terakhir diubah UU No. 1 Tahun 2024) & KUHP Baru (UU No. 1 Tahun 2023):** Sejak berlakunya KUHP Baru (2 Januari 2026) dan UU No. 1 Tahun 2026, larangan akses ilegal (semula Pasal 30 & 46 UU ITE) pindah ke **Pasal 332 KUHP**, dan larangan intersepsi/penyadapan non-publik (semula Pasal 31 & 47 UU ITE) dirujuk ke **Pasal 258 UU No. 1 Tahun 2023**.
* **PP No. 71 Tahun 2019 (PP PSTE):** Pasal 14 mewajibkan penyelenggara sistem elektronik menjalankan prinsip pelindungan data pribadi (pengumpulan terbatas/spesifik dengan persetujuan, keamanan data, pemberitahuan kegagalan pelindungan data, dan penghapusan data).

---

<div align="center">

<img src="./assets/mascot-detective.png" alt="MUROT-SCA Ready" width="110" />

**MUROT-SCA — Mulet Rorotan Smart Chatting Assistant**  
*Dibangun untuk memperkenalkan konsep komunikasi WhatsApp yang lebih cerdas, terarah, dan tetap berada dalam kendali manusia.*

</div>