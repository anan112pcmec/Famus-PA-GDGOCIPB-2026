package smart_classification

import (
	"sort"
	"strings"
	"unicode"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"

)

var ChatTypeKeyWord = map[string][]string{
	// 1. OBROLAN_ANCAMAN — 100 item (intimidasi, pemerasan, doxing, teror, tagih utang kasar)
	models_enums.ChatAncaman: {
		// --- Ancaman Eksplisit & Intimidasi Umum (35 item) ---
		"ancam", "mengancam", "ancaman", "ancaman fisik", "ancaman nyata",
		"ancaman serius", "gw ancam", "gua ancam", "gue ancam", "aku ancam",
		"awas lu", "awas kamu", "awas aja lu", "awas lo", "awas kau",
		"jangan macem-macem", "jangan macam-macam", "jangan berani-berani", "rasain nanti", "rasain akibatnya",
		"tanggung akibatnya", "tanggung sendiri", "habis lu", "habis kamu", "habis lo",
		"mampus lu", "mampus kamu", "kelar lu", "kelar hidup lu", "tammat lu",
		"tamat riwayat lu", "intimidasi", "mengintimidasi", "teror", "gw teror",

		// --- Teror & Ancaman Kehidupan/Keselamatan (30 item) ---
		"teror lu", "meneror", "gak bakal selamat", "ga bakal selamat", "tidak bakal selamat",
		"gak bakal aman", "ga bakal aman", "hidup lu ga tenang", "hidup lu gak tenang", "gak akan tenang",
		"gw hancurin", "hancurin hidup lu", "hancurkan hidup lu", "rusak hidup lu", "rusak nama lu",
		"gw habisin", "habisin lu", "gw beresin lu", "gw sikat lu", "gw bungkam lu",
		"jangan lari", "lari ke mana pun", "gak bisa kabur", "ga bisa kabur", "gw kejar lu",
		"gw kejar terus", "nyawa lu", "taruhan nyawa", "tutup usia", "celaka lu",

		// --- Kekerasan Fisik & Penganiayaan (45 item) ---
		"hajar", "gw hajar", "hajar lu", "gebukin", "gw gebukin",
		"gebukin lu", "digebukin", "pukul", "gw pukul", "pukulin",
		"tampol", "gw tampol", "tampar", "tonjok", "gw tonjok",
		"jotos", "hajar sampai bonyok", "bonyok lu", "babak belur", "gw injek",
		"tendang", "cecek", "cekik", "gw cekik", "banting",
		"keroyok", "dikeroyok", "gw keroyok", "bawa massa", "panggil preman",
		"sewa preman", "kirim preman", "siksa", "gw siksa", "disiksa",
		"sakiti", "gw sakiti", "menyakiti lu", "lukai", "melukai",
		"aniaya", "penganiayaan", "kasih pelajaran", "gw kasih pelajaran", "main kasar",

		// --- Senjata Tajam, Pembunuhan & Penculikan (35 item) ---
		"bacok", "gw bacok", "dibacok", "tusuk", "gw tusuk",
		"ditusuk", "tikam", "gorok", "potong leher", "tembak",
		"gw tembak", "ditembak", "bawa senjata", "bawa pisau", "bawa celurit",
		"bawa parang", "bawa golok", "bawa pistol", "bunuh", "gw bunuh",
		"membunuh", "pembunuhan", "ancaman bunuh", "gw matiin lu", "gua matiin lu",
		"gue matiin lu", "bikin mati", "gw bikin mati", "lenyapkan", "hilangkan nyawa",
		"celakai", "mencelakai", "mencelakakan", "culik", "gw culik",

		// --- Pemerasan, Palak & Tebusan (30 item) ---
		"peras", "memeras", "pemerasan", "diperas", "tebusan",
		"uang tebusan", "palak", "malak", "dipalak", "uang keamanan",
		"uang tutup mulut", "kirim duit sekarang", "transfer sekarang juga", "tf sekarang atau", "bayar sekarang atau",
		"kalau duit gak balik", "kalo duit gak balik", "kalau duit ga balik", "kalau gak bayar", "kalau ga bayar",
		"kalo ga bayar", "kalo gak bayar", "bayar atau", "kirim atau", "kalo gak transfer",
		"kalau gak tf", "kalo ga tf", "lunasi atau", "kalau gak lunas", "serahkan uang",

		// --- Debt Collector Kasar & Intimidasi Utang (25 item) ---
		"debt collector", "dc lapangan", "dc datang", "tim lapangan datang", "penagih utang",
		"penagih hutang", "tagih paksa", "paksa bayar", "sita paksa", "sita barang",
		"obrak-abrik rumah", "gertak", "menggertak", "bikin malu sekampung", "bikin malu keluarga",
		"bikin malu di kantor", "datangin kantor lu", "datangin rumah buat tagih", "samperin bawa orang", "labrak",
		"gw labrak", "dilabrak", "nyuruh orang datang", "suruh orang ke rumah", "cek alamat lu",

		// --- Doxing, Sebar Data Pribadi & Kontak (35 item) ---
		"doxing", "doxxing", "sebar data", "sebarkan data", "data pribadi lu gw sebar",
		"bocorin data", "bocor data", "sebar ktp", "sebar foto ktp", "sebar kk",
		"sebar nik", "sebar nomor", "bocorin nomor", "sebar alamat", "bocorin alamat",
		"sebar lokasi", "sebar kontak", "hubungi semua kontak", "kontak darurat gw hubungi", "blast ke kontak",
		"sebar ke semua kontak", "sebar ke grup", "sebar ke sosmed", "sebar ke kantor", "sebar ke kampus",
		"sebar ke keluarga", "sebar ke bos", "sebar ke temen", "sebar rekening", "sebar slip gaji",
		"ancam sebar data", "sebar info pribadi", "gw lacak alamat", "lacak lokasi lu", "lacak hp lu",

		// --- Ancaman Sebar Foto, Video, Chat & Aib (30 item) ---
		"sebar foto", "foto lu gw sebar", "foto kamu gw sebar", "foto syur", "foto bugil",
		"sebar video", "video lu gw sebar", "video kamu gw sebar", "video vulgar", "video aib",
		"sebar aib", "bongkar aib", "bocorin aib", "sebar rahasia", "bocorin rahasia",
		"chat lu gw sebar", "screenshot gw sebar", "ss gw sebar", "sebar ke semua", "gw viralin aib lu",
		"gw viralin muka lu", "bikin malu lu", "ancaman sebar", "ancaman sebar foto", "ancaman sebar video",
		"revenge porn", "edit foto lu", "sebar rekaman", "rekaman lu gw sebar", "blackmail",

		// --- Ancaman Keluarga, Rumah, Properti & Paksa (20 item) ---
		"ancam keluarga", "ganggui keluarga", "ganggu keluarga lu", "sasar keluarga", "target keluarga",
		"anak lu gak aman", "istri lu gak aman", "orang tua lu", "bakar rumah", "gw bakar",
		"lempar batu", "pecahin kaca", "rusak barang", "rusak rumah", "rusak motor",
		"rusak mobil", "ancam bunuh diri", "bikin celaka", "gak bakal gw biarin", "ga bakal gw lepas",

		// --- Ancaman Hukum, Reputasi & Pelecehan/Stalking (15 item) ---
		"laporin polisi", "polisikan lu", "tuntut lu", "gw tuntut", "meja hijau",
		"gugat lu", "bawa ke hukum", "pidanakan lu", "penjarain lu", "masuk penjara",
		"gw buntutin", "diikuti terus", "stalking", "awasin gerak-gerik", "gw awasin lu",
	},

	// 2. OBROLAN_SPAM — 300 item (judi online, pinjol ilegal, phishing/OTP, APK palsu, promo massal)
	models_enums.ChatSpam: {
		// --- 110 item lama ---
		"slot", "slot gacor", "gacor", "gacor hari ini", "maxwin",
		"jp paus", "jackpot", "scatter", "zeus", "olympus",
		"pragmatic", "judi online", "judol", "togel", "toto",
		"bandar", "agen bola", "parlay", "deposit murah", "depo",
		"withdraw", "link gacor", "rtp live", "bocoran rtp", "situs resmi",
		"pinjol", "pinjaman online", "pinjol ilegal", "dana cepat", "cair cepat",
		"tanpa agunan", "tanpa jaminan", "tanpa bi checking", "limit besar", "bunga ringan",
		"bunga rendah", "ktp cair", "kredit cepat", "menang hadiah", "selamat anda menang",
		"pemenang undian", "hadiah uang", "hadiah mobil", "undian berhadiah", "giveaway palsu",
		"klaim hadiah", "ambil hadiah", "voucher gratis", "saldo gratis", "transfer gratis",
		"kuota gratis", "bansos cair", "bantuan pemerintah", "subsidi pemerintah", "klik link",
		"link ini", "tautan berikut", "verifikasi sekarang", "verifikasi akun", "akun dibekukan",
		"akun diblokir", "akun terblokir", "rekening diblokir", "kartu diblokir", "aktivitas mencurigakan",
		"konfirmasi sekarang", "update data", "perbarui data", "login ulang", "reset password",
		"kode otp", "kirim otp", "minta otp", "jangan bagikan otp", "kode verifikasi",
		"kirim pin", "minta pin", "nomor cvv", "kode cvv", "masukkan password",
		"undangan.apk", "resi.apk", "surat.apk", "tilang.apk", "tagihan.apk",
		"file apk", "install apk", "unduh aplikasi", "download file", "cek resi apk",
		"foto paket", "surat tilang", "kurir paket", "terbatas hari ini", "promo terbatas",
		"diskon gila", "cuci gudang", "flash sale", "penawaran spesial", "broadcast",
		"sebarkan pesan", "forward pesan", "pesan berantai", "investasi bodong", "profit pasti",
		"auto cuan", "kerja paruh waktu", "like subscribe dibayar", "penghasilan tambahan", "lowongan klik link",

		// --- Judi Online, Slot & Taruhan Tambahan (30 item) ---
		"slot online", "slot88", "slot777", "mahjong ways", "gates of olympus",
		"starlight princess", "sweet bonanza", "pg soft", "joker123", "sbobet",
		"situs gacor", "link alternatif", "pola gacor", "info rtp", "bocoran slot",
		"anti rungkad", "anti boncos", "sensational", "free spin", "buy spin",
		"bonus new member", "bonus deposit", "depo 10k", "depo 25k", "depo receh",
		"wd cepat", "wd lancar", "mix parlay", "taruhan bola", "prediksi togel",

		// --- Pinjol Ilegal, Gestun & Kredit Abal-Abal (25 item) ---
		"pinjam cair", "langsung cair", "cair 5 menit", "cair dalam hitungan menit", "pinjaman kilat",
		"pinjaman tanpa ktp", "dana tunai cepat", "solusi dana", "tenor panjang", "acc cepat",
		"tanpa survey", "tanpa slik", "modal ktp", "cukup ktp", "gestun",
		"jasa gestun", "tarik tunai limit", "jasa hapus bi checking", "jasa galbay", "paylater cair",
		"limit pinjol", "cicilan ringan", "bunga 0%", "ajukan sekarang", "daftar pinjaman",

		// --- Phishing, OTP, Bank & Akun Palsu (30 item) ---
		"tarif transaksi baru", "perubahan tarif", "biaya admin baru", "biaya bulanan", "setuju perubahan tarif",
		"formulir pembatalan", "batalkan transaksi", "kartu kadaluarsa", "blokir sementara", "akun ditangguhkan",
		"akun dinonaktifkan", "login mencurigakan", "perangkat baru", "akses tidak sah", "konfirmasi data",
		"verifikasi ktp", "verifikasi wajah", "kirim kode", "sebutkan kode", "kode rahasia",
		"password sementara", "ubah password", "kata sandi", "masukkan pin", "cek saldo klik",
		"klaim cashback", "shortlink", "bit.ly", "tinyurl", "link resmi",

		// --- APK Berbahaya, Modus Undangan, Kurir & Surat Palsu (25 item) ---
		"undangan pernikahan.apk", "undangan nikah.apk", "paket.apk", "kurir.apk", "e-tilang.apk",
		"pajak.apk", "bpjs.apk", "invoice.apk", "nota.apk", "lamaran.apk",
		"cek foto paket", "lihat foto paket", "buka file", "buka lampiran", "install sekarang",
		"aplikasi resmi", "update aplikasi", "pdf palsu", "surat panggilan", "surat pemanggilan",
		"denda tilang", "bayar tilang", "surat pajak", "cek surat", "foto resi",

		// --- Hadiah Palsu, Giveaway, Bansos & Kuota Gratis (25 item) ---
		"selamat terpilih", "nomor terpilih", "anda beruntung", "pemenang giveaway", "gebuk hadiah",
		"hadiah jutaan", "hadiah emas", "hadiah motor", "hadiah hp", "hadiah iphone",
		"iphone gratis", "uang tunai gratis", "saldo dana gratis", "dana kaget palsu", "thr gratis",
		"kode redeem gratis", "diamond gratis", "pulsa gratis", "token listrik gratis", "listrik gratis",
		"subsidi bbm", "blt cair", "bansos 2026", "daftar bansos", "cek penerima bansos",

		// --- Investasi Bodong, Crypto Scam & Task Scam (25 item) ---
		"titip dana", "trading otomatis", "robot trading", "profit harian", "cuan harian",
		"untung berlipat", "modal kecil untung besar", "tanpa risiko", "anti rugi", "jaminan profit",
		"return tinggi", "money game", "skema ponzi", "crypto gratis", "airdrop palsu",
		"doubler crypto", "group sinyal", "grup vip", "mentor trading", "kerja dari rumah dibayar",
		"komisi harian", "dibayar per like", "dibayar per klik", "tugas mudah dibayar", "misi berbayar",

		// --- Promo Massal, Broadcast, Pesan Berantai & Hoaks (30 item) ---
		"urgent!!", "cepetan!", "buruan!", "jangan sampai ketinggalan", "slot terbatas",
		"kuota terbatas", "stok terbatas", "hanya hari ini", "berlaku hari ini", "kesempatan terakhir",
		"diskon 90%", "diskon hingga", "murah banget", "harga miring", "cuci gudang pabrik",
		"obral besar", "promo spesial", "promo hari ini", "iklan massal", "chat sekarang",
		"hubungi admin sekarang", "daftar sekarang juga", "sebarkan ke grup", "teruskan pesan ini", "kirim ke 10 orang",
		"jangan berhenti di anda", "info penting sebarkan", "wajib sebarkan", "obat kuat", "pelangsing instan",
	},

	// 3. OBROLAN_TRANSAKSIONAL — 120 item (transfer, bukti bayar, tagihan, utang, patungan, gaji, slang nominal)
	models_enums.ChatTransaksional: {
		// --- 134 item lama (duplikat "kredit" dihapus) ---
		"transfer", "tf", "udah tf", "sudah tf", "udah transfer",
		"sudah transfer", "gw tf", "gw transfer", "tf balik", "transferan",
		"dana masuk", "kredit", "debit", "mutasi", "transfer berhasil",
		"pembayaran sukses", "pembayaran berhasil", "pembayaran diterima", "sudah masuk", "udah masuk",
		"lunas", "pelunasan", "bayar", "pembayaran", "dibayar",
		"bukti transfer", "bukti tf", "struk", "nota", "kuitansi",
		"kwitansi", "invoice", "faktur", "tagihan", "tagih",
		"tagihan listrik", "tagihan air", "tagihan internet", "pln", "pdam",
		"bpjs", "wifi", "indihome", "cicilan", "angsuran",
		"sewa", "kontrakan", "kos", "iuran", "utang",
		"hutang", "piutang", "pinjam uang", "pinjem duit", "pinjam duit",
		"talangin", "nalangin", "ganti uang", "ganti duit", "ganti makan",
		"ganti ongkir", "patungan", "split bill", "uang kas", "reimburse",
		"reimbursement", "klaim biaya", "gaji", "gajian", "slip gaji",
		"thr", "bonus", "fee proyek", "honor", "komisi",
		"dp", "down payment", "booking fee", "cashback", "refund",
		"pengembalian dana", "top up", "topup", "saldo", "qris",
		"virtual account", "va", "m-banking", "rekening", "no rek",
		"norek", "e-wallet", "gopay", "ovo", "shopeepay",
		"linkaja", "harga", "total bayar", "grand total", "ongkir",
		"biaya", "tarif", "estimasi harga", "penawaran harga", "jual",
		"beli", "order", "pesanan", "checkout", "co",
		"cod", "po", "pre-order", "nominal", "rp",
		"rupiah", "rb", "ribu", "jt", "juta",
		"setengah juta", "seceng", "goceng", "ceban", "noban",
		"jigo", "gocap", "goban", "cepek", "pego",
		"transaksi gagal", "transfer gagal", "dibatalkan", "kedaluwarsa",

		// --- Konfirmasi, Status & Arah Transfer (20 item) ---
		"kirim uang", "kirim duit", "uang masuk", "uang keluar", "dana keluar",
		"udah bayar", "sudah bayar", "belum bayar", "belum tf", "nanti gw tf",
		"ntar gw tf", "besok gw tf", "udah masuk kan", "cek mutasi", "cek rekening",
		"cek saldo", "sukses transfer", "transaksi sukses", "transaksi berhasil", "transaksi diproses",

		// --- Bukti Bayar, Dokumen & Administrasi Keuangan (20 item) ---
		"resi", "e-receipt", "receipt", "billing", "bill",
		"bill payment", "bukti bayar", "bukti lunas", "bukti pembayaran", "ss transfer",
		"screenshot transfer", "screenshot tf", "no transaksi", "id transaksi", "kode pembayaran",
		"kode bayar", "kode booking", "referensi", "no referensi", "rekapan",

		// --- Tagihan, Utilitas, Pajak & Langganan (25 item) ---
		"token listrik", "pulsa", "paket data", "kuota", "pascabayar",
		"prabayar", "tagihan kartu kredit", "iuran bulanan", "uang bulanan", "uang sekolah",
		"spp", "ukt", "iuran warga", "iuran rt", "uang sampah",
		"uang keamanan", "pbb", "pajak", "pajak kendaraan", "stnk",
		"langganan", "subscription", "perpanjangan", "netflix", "spotify",

		// --- Utang-Piutang, Pinjam & Patungan (20 item) ---
		"pinjem uang", "ngutang", "hutangan", "bayar utang", "bayar hutang",
		"lunasi utang", "tagih utang", "jatuh tempo", "tempo", "tenggat bayar",
		"talangi", "ditalangin", "gantiin", "ganti bensin", "ganti parkir",
		"patungan makan", "patungan kado", "saeran", "urunan", "bantu bayar",

		// --- Bank, Metode Bayar & E-Wallet (25 item) ---
		"bca", "bri", "bni", "mandiri", "bsi",
		"btn", "cimb", "danamon", "permata", "jenius",
		"seabank", "bank jago", "blu", "ocbc", "dana",
		"flazz", "emoney", "e-money", "brizzi", "tapcash",
		"mbanking", "internet banking", "mobile banking", "bi fast", "bi-fast",

		// --- Rincian Nominal, Biaya & Status Gagal/Pending (20 item) ---
		"transfer balik", "transfer ulang", "tf ulang", "kurang bayar", "lebih bayar",
		"kembalian", "sisa bayar", "sisa tagihan", "total tagihan", "subtotal",
		"admin bank", "biaya admin", "biaya layanan", "ppn", "diskon",
		"potongan harga", "pembayaran gagal", "pembayaran tertunda", "pending", "expired",

		// --- Jual Beli, Harga, Jasa & Ongkir (20 item) ---
		"open po", "close po", "ready stock", "stok ready", "sold out",
		"deal harga", "nego", "net", "harga net", "harga spesial",
		"biaya kirim", "gratis ongkir", "free ongkir", "packing", "biaya packing",
		"asuransi kirim", "titip beli", "jastip", "fee jastip", "upah",

		// --- Slang Nominal & Pecahan Rupiah (16 item) ---
		"idr", "seribu", "dua ribu", "lima ribu", "sepuluh ribu",
		"dua puluh ribu", "lima puluh ribu", "seratus ribu", "jutaan", "cepe",
		"noceng", "samceng", "gope", "gopek", "setengah jt",
		"miliar",
	},
	// 4. OBROLAN_PEKERJAAN — 110 item (kantor, koordinasi kerja, revisi, deadline, rapat, izin/cuti, klien)
	models_enums.ChatPekerjaan: {
		// --- 125 item lama (termasuk "kerja", "pekerjaan", "kerjaan") ---
		"kerja", "pekerjaan", "kerjaan", "kantor", "office",
		"wfo", "wfh", "hybrid", "shift", "jadwal shift",
		"lembur", "overtime", "absen", "absensi", "presensi",
		"izin", "izin sakit", "cuti", "pengajuan cuti", "sakit",
		"atasan", "bos", "boss", "manager", "manajer",
		"supervisor", "spv", "team lead", "tech lead", "direktur",
		"hrd", "hr", "rekan kerja", "tim", "divisi",
		"departemen", "klien", "client", "stakeholder", "vendor",
		"rapat", "meeting", "meet", "zoom", "gmeet",
		"standup", "daily sync", "sync", "sprint", "kickoff",
		"briefing", "brief", "notulen", "agenda", "jadwal rapat",
		"deadline", "tenggat", "due date", "hari ini jam", "sore ini",
		"revisi", "perbaiki", "update progress", "progress", "status pengerjaan",
		"follow up", "fu", "koordinasi", "konfirmasi", "approval",
		"acc", "tanda tangan", "ttd", "disetujui", "review",
		"feedback", "evaluasi", "kpi", "okr", "target kerja",
		"laporan", "report", "presentasi", "deck", "pitch",
		"slide", "proposal", "dokumen", "file kerja", "draft",
		"mou", "kontrak", "nda", "surat resmi", "email",
		"tiket", "task", "ticket", "issue", "bug",
		"deploy", "rilis", "release", "production", "staging",
		"server", "database", "api", "desain logo", "asset klien",
		"bikinin logo", "edit desain", "rekrutmen", "interview", "wawancara",
		"lamaran", "cv", "portofolio", "onboarding", "offboarding",
		"pic", "tanggung jawab", "pembagian tugas", "delegasi", "handover",

		// --- Pertanian, Perkebunan & Lapangan (35 item) ---
		"cangkul", "pacul", "sabit", "arit", "traktor",
		"bajak", "pupuk", "kompos", "pestisida", "herbisida",
		"semprot", "sprayer", "benih", "bibit", "semai",
		"panen", "pascapanen", "lahan", "kebun", "sawah",
		"bedengan", "irigasi", "pompa air", "kincir angin", "greenhouse",
		"penyiraman", "hama", "gulma", "tanam", "tani",
		"petani", "buruh tani", "mandor kebun", "kandang", "ternak",

		// --- Konstruksi, Bangunan & Teknik Sipil (35 item) ---
		"proyek", "site", "lapangan", "tukang", "kuli",
		"mandor", "semen", "pasir", "batu bata", "bata ringan",
		"beton", "cor", "ngecor", "bekisting", "scaffolding",
		"bor", "gerinda", "palu", "gergaji", "meteran",
		"waterpass", "sekop", "trowel", "cat", "plester",
		"aci", "pondasi", "struktur", "besi beton", "rangka baja",
		"las", "tukang las", "blueprint", "rab", "renovasi",

		// --- Kelistrikan, Otomotif & Mekanik (30 item) ---
		"kabel", "stop kontak", "mcb", "panel listrik", "trafo",
		"genset", "inverter", "aki", "voltase", "ampere",
		"multimeter", "avometer", "solder", "korslet", "grounding",
		"instalasi listrik", "wiring", "mesin", "dinamo", "bearing",
		"kunci pas", "obeng", "tang", "kompresor", "dongkrak",
		"servis mesin", "sparepart", "oli", "maintenance", "bengkel",

		// --- Gudang, Logistik, Ekspedisi & Operasional (25 item) ---
		"gudang", "warehouse", "stok", "stock opname", "inventaris",
		"inventory", "forklift", "palet", "packing", "bongkar muat",
		"muatan", "armada", "supir", "driver", "surat jalan",
		"manifest", "loading", "unloading", "distribusi", "pengiriman",
		"kurir", "sortir", "barcode", "label", "logistik",

		// --- Manufaktur, Pabrik & K3 (20 item) ---
		"pabrik", "produksi", "line produksi", "operator", "assembly",
		"qc", "quality control", "sop", "kalibrasi", "inspeksi",
		"bahan baku", "work order", "shift malam", "shift pagi", "apd",
		"helm proyek", "k3", "keselamatan kerja", "safety briefing", "hazard",

		// --- Kesehatan, Dapur, Perhotelan & Perdagangan (20 item) ---
		"jaga malam", "shift jaga", "rekam medis", "pasien", "rujukan",
		"farmasi", "laboratorium", "dapur", "kitchen", "prep",
		"stok bahan", "plating", "housekeeping", "room service", "check-in",
		"kasir", "pos", "closing", "opening", "rekap harian",

		// --- Tambahan Non-IT: Garmen, Bengkel & Tambak/Bengkel Las (10 item) ---
		"jahit", "mesin jahit", "pola kain", "sablon", "bubut",
		"elektroda", "tambak", "jaring", "pakan", "outlet",
	},

	// 5. OBROLAN_PRODUCTIVE — 110 item (belajar, kuliah, kursus, proyek pribadi, riset, habit, olahraga)
	models_enums.ChatProductive: {
		// --- 125 item lama ---
		"belajar", "study", "study group", "kelompok belajar", "belajar bareng",
		"kuliah", "matkul", "perkuliahan", "kampus", "dosen",
		"dospem", "asdos", "tugas kuliah", "tugas sekolah", "pr",
		"ujian", "uts", "uas", "kuis", "quiz",
		"try out", "tryout", "utbk", "snbt", "snbp",
		"ielts", "toefl", "cpns", "beasiswa", "scholarship",
		"skripsi", "tesis", "disertasi", "tugas akhir", "sempro",
		"semhas", "sidang", "bimbingan", "praktikum", "laporan praktikum",
		"makalah", "paper", "jurnal", "riset", "research",
		"penelitian", "literasi", "bedah buku", "baca buku", "rangkuman",
		"catatan", "kursus", "les", "bimbel", "privat",
		"kelas", "class", "course", "online course", "bootcamp",
		"workshop", "webinar", "seminar", "pelatihan", "training",
		"sertifikasi", "sertifikat", "diklat", "mentoring", "mentor",
		"coaching", "coach", "tutor", "sharing session", "diskusi ilmiah",
		"pengembangan diri", "self improvement", "self growth", "produktivitas", "productivity",
		"proyek pribadi", "side project", "projek sampingan", "portofolio pribadi", "open source",
		"hackathon", "lomba", "kompetisi", "olimpiade", "ctf",
		"pkm", "coding", "ngoding", "belajar python", "belajar go",
		"belajar rust", "bikin app", "bikin web", "eksperimen", "prototype",
		"target", "goals", "resolusi", "rencana", "roadmap",
		"planning", "mindset", "kebiasaan", "habit", "rutinitas",
		"time management", "to-do list", "journaling", "refleksi", "evaluasi diri",
		"olahraga", "workout", "gym", "fitness", "lari",
		"jogging", "jadwal latihan", "latihan", "sepeda", "calisthenics",

		// --- Jalan-jalan, Traveling & Eksplorasi (35 item) ---
		"jalan jalan", "jalan-jalan", "healing", "refreshing", "liburan",
		"trip", "roadtrip", "road trip", "staycation", "backpacker",
		"solo trip", "city tour", "wisata", "piknik", "tamasyah",
		"tamasya", "outbound", "field trip", "study tour", "edutrip",
		"itinerary", "explore", "eksplor", "jelajah", "petualangan",
		"adventure", "touring", "riding", "sunmori", "night ride",
		"ke pantai", "ke gunung", "ke puncak", "mudik", "pulang kampung",

		// --- Hangout, Nongkrong & Kumpul Santai (30 item) ---
		"hangout", "nongkrong", "nongki", "ngopi", "ngafe",
		"cafe hopping", "coffee shop", "coworking", "wfc", "work from cafe",
		"kumpul bareng", "main bareng", "ketemuan", "meetup", "meet up",
		"catch up", "quality time", "family time", "me time", "self reward",
		"reuni", "bukber", "halal bihalal", "karaoke", "nonton",
		"nobar", "bioskop", "museum", "pameran", "exhibition",

		// --- Olahraga Outdoor, Alam & Kebugaran Tambahan (30 item) ---
		"hiking", "mendaki", "camping", "kemah", "trekking",
		"trail run", "marathon", "fun run", "gowes", "sepedaan",
		"futsal", "mini soccer", "badminton", "bultang", "basket",
		"voli", "tenis", "padel", "renang", "diving",
		"snorkeling", "panjat tebing", "bouldering", "yoga", "pilates",
		"meditasi", "mindfulness", "stretching", "spar", "sparring",

		// --- Hobi Kreatif, Skill Santai & Ekspresi (30 item) ---
		"fotografi", "hunting foto", "videografi", "editing", "gambar",
		"menggambar", "sketching", "melukis", "menulis", "writing",
		"ngeblog", "podcast", "musik", "main gitar", "jamming",
		"latihan band", "masak", "baking", "berkebun", "gardening",
		"diy", "rakit", "oprek", "tinkering", "robotika",
		"iot", "elektronika", "memancing", "mancing", "catur",

		// --- Wisata Edukasi, Event & Aktivitas Sosial (25 item) ---
		"konser", "festival", "bazaar", "expo", "conference",
		"konferensi", "community event", "kopdar", "kumpul komunitas", "gathering",
		"volunteer", "relawan", "baksos", "bakti sosial", "pengabdian",
		"organisasi", "kepanitiaan", "panitia", "bem", "hima",
		"ukm", "kajian", "pengajian", "komunitas", "networking",

		// --- Kulineran & Eksplorasi Tempat (25 item) ---
		"kulineran", "hunting kuliner", "makan bareng", "dinner bareng", "lunch bareng",
		"brunch", "sarapan bareng", "taman", "alun alun", "galeri seni",
		"perpustakaan", "perpus", "co-working space", "toko buku", "gramedia",
		"pasar seni", "perpustakaan kota", "car free day", "cfd", "sunset",
		"sunrise", "stargazing", "spot foto", "hidden gem", "itinerari",
	},

	// 6. OBROLAN_CURHAT — 110 item (emosi, stres, konflik personal, keluh kesah, krisis mental)
	models_enums.ChatCurhat: {
		// --- 115 item lama ---
		"curhat", "cerita dong", "pengen cerita", "mau cerita", "dengerin gw",
		"dengerin aku", "sedih", "lagi sedih", "sedih banget", "nangis",
		"mewek", "galau", "patah hati", "sakit hati", "nyesek",
		"sesak", "kecewa", "kecewa banget", "terluka", "hancur",
		"down", "drop", "lemah", "capek", "capek banget",
		"lelah", "burnout", "muak", "bosan hidup", "stres",
		"stress", "tertekan", "banyak pikiran", "overthinking", "ovt",
		"cemas", "anxiety", "khawatir", "takut", "panik",
		"parno", "gelisah", "tidak tenang", "ga tenang", "gak tenang",
		"marah", "emosi", "kesel", "kesal", "jengkel",
		"benci", "dendam", "frustrasi", "putus asa", "hopeless",
		"kesepian", "sepi", "sendirian", "gak punya teman", "ga punya temen",
		"merasa sendiri", "dikucilkan", "diabaikan", "gak dihargai", "ga dianggap",
		"minder", "insecure", "gak percaya diri", "merasa gagal", "gagal terus",
		"nyesel", "menyesal", "salah banget", "berdosa", "trauma",
		"mimpi buruk", "gak bisa tidur", "susah tidur", "insomnia", "berantem",
		"bertengkar", "ribut", "konflik", "masalah keluarga", "masalah rumah",
		"ortu marah", "broken home", "putus", "diputusin", "diselingkuhin",
		"selingkuh", "toxic", "capek sama hidup", "capek banget hidup", "pengen nyerah",
		"mau nyerah", "pengen ngilang", "mau ngilang", "pengen mati", "ingin mati",
		"bunuh diri", "self harm", "nyakitin diri", "sakitin diri", "gak kuat lagi",
		"ga kuat lagi", "butuh bantuan", "tolongin aku", "bantu aku", "krisis",
		"terlalu berat", "beban hidup", "berat banget", "gak tau harus gimana", "bingung banget",

		// --- Pembuka Curhat & Butuh Teman Bicara (20 item) ---
		"boleh cerita", "bisa dengerin", "temenin gw", "temenin aku", "butuh temen",
		"butuh teman", "pengen peluk", "butuh peluk", "gak ada yang ngerti", "ga ada yang ngerti",
		"pengen nangis", "mau nangis", "gak bisa nahan", "mau tumpahin", "udah gak tahan",
		"ga tahan lagi", "gak tahan lagi", "jujur gw capek", "jujur aku capek", "boleh ngeluh",

		// --- Sedih, Hampa, Rindu & Patah Hati (30 item) ---
		"ambyar", "hampa", "kosong banget", "mati rasa", "numb",
		"bad mood", "badmood", "mood jelek", "mood ancur", "mood hancur",
		"broken", "heartbreak", "heartbroken", "gagal move on", "belum move on",
		"susah move on", "kangen berat", "kangen banget", "merindukan", "terpuruk",
		"rapuh", "retak", "pilu", "nestapa", "nelangsa",
		"putus cinta", "cinta bertepuk sebelah tangan", "di-ghosting", "ghosting", "ditinggal pergi",

		// --- Lelah Mental, Tekanan & Kehilangan Arah (25 item) ---
		"capek mental", "lelah mental", "mental breakdown", "breakdown", "exhausted",
		"drained", "kewalahan", "overwhelmed", "kehilangan arah", "hilang arah",
		"tersesat", "stagnan", "bosen banget", "jenuh", "jenuh banget",
		"muak banget", "eneg", "gak ada semangat", "ga ada semangat", "hilang semangat",
		"demotivasi", "males banget hidup", "capek berpura-pura", "pura-pura kuat", "capek pura-pura",

		// --- Cemas, Ragu Diri, Rasa Bersalah & Overthinking (25 item) ---
		"takut gagal", "takut sendirian", "takut ditinggal", "takut banget", "panic attack",
		"deg-degan", "kepikiran terus", "mikirin terus", "gak tenang banget", "kacau pikiran",
		"pikiran kacau", "otak penuh", "kepala penuh", "kepala mau pecah", "nyalahin diri",
		"salahin diri", "gak berguna", "ga berguna", "merasa beban", "jadi beban",
		"rendah diri", "malu banget", "penyesalan", "dihantui", "terbayang terus",

		// --- Konflik Asmara, Pertemanan & Keluarga (35 item) ---
		"berantem sama pacar", "berantem sama pasangan", "berantem sama ortu", "berantem sama temen", "diomelin ortu",
		"dimarahin ortu", "dimarahin terus", "ditekan ortu", "dibanding-bandingin", "dibandingin terus",
		"gak didukung", "ga didukung", "dituntut terus", "ekspektasi tinggi", "keluarga toxic",
		"lingkungan toxic", "hubungan toxic", "teman toxic", "pacar toxic", "dikhianati",
		"ditusuk dari belakang", "dibohongin", "dipermainkan", "dimanfaatin", "di-php",
		"digantungin", "gak diperjuangkan", "cuma jadi opsi", "ditolak", "dicuekin",
		"didiemin", "berubah banget", "kehilangan", "ditinggal meninggal", "berduka",

		// --- Slang Indo-English & Gaya Chat WA (25 item) ---
		"sad", "so sad", "crying", "depressed", "depresi",
		"mental health", "not okay", "im not okay", "i'm not okay", "gak baik-baik aja",
		"ga baik-baik aja", "tired", "so tired", "lonely", "empty",
		"hurt", "brokenhearted", "stressful", "vent", "venting",
		"ngeluh", "keluh kesah", "sampah pikiran", "capek batin", "sakit batin",

		// --- Sinyal Krisis Berat / Darurat untuk Urgency URGENT (25 item) ---
		"mau mengakhiri hidup", "mengakhiri hidup", "pengen akhiri hidup", "gak pengen bangun", "pengen tidur selamanya",
		"tidur selamanya", "mending gw gak ada", "mending aku gak ada", "gak ada gunanya hidup", "hidup gak ada arti",
		"tidak ada harapan", "gak ada harapan", "ga ada harapan", "udah di ujung", "gak sanggup lagi",
		"ga sanggup lagi", "mau pergi jauh", "pengen pergi selamanya", "sayat tangan", "potong nadi",
		"overdosis", "dipukuli", "kekerasan", "kdrt", "sedang dalam bahaya",
	},

	// 7. OBROLAN_BIASA — 100 item (sapaan, basa-basi, candaan, balasan singkat, ajakan santai)
	models_enums.ChatBiasa: {
		// --- 105 item lama ---
		"p", "pp", "ppp", "halo", "hai",
		"hi", "hey", "hei", "oy", "oi",
		"woy", "woi", "assalamualaikum", "salam", "waalaikumsalam",
		"selamat pagi", "selamat siang", "selamat sore", "selamat malam", "pagi",
		"siang", "sore", "malam", "met pagi", "met malam",
		"apa kabar", "gimana kabarnya", "sehat?", "lagi apa", "lagi ngapain",
		"ngapain", "dimana", "di mana", "posisi", "udah makan",
		"dah makan", "udah bangun", "udah tidur", "belum tidur", "lagi santai",
		"gabut", "bosen", "bisa nelpon", "bisa call", "tes",
		"test", "ping", "bro", "cuy", "gan",
		"lur", "gaes", "guys", "bang", "mas",
		"mbak", "kak", "ok", "oke", "okey",
		"sip", "siap", "yoi", "iya", "ya",
		"yup", "yap", "oh", "ohh", "ooh",
		"makasih", "thanks", "thank you", "sama-sama", "sami-sami",
		"aman", "mantap", "keren", "bagus", "gaskeun",
		"gas", "hayuk", "ayok", "yuk", "nongkrong",
		"main yuk", "makan bareng", "ngopi yuk", "hangout", "mabar",
		"wkwk", "wkwkwk", "haha", "hahaha", "hehe",
		"xixi", "kwkw", "lol", "lmao", "becanda",
		"canda", "candaan", "parah lu", "awas lu wkwk", "ga traktir wkwk",

		// --- Sapaan, Salam & Panggilan Santai (40 item) ---
		"pppp", "halo bro", "halo bang", "halo kak", "halo gaes",
		"hai bro", "hai kak", "hai gaes", "assalamu'alaikum", "wa'alaikumsalam",
		"slmt pagi", "slmt siang", "slmt sore", "slmt malam", "met siang",
		"met sore", "selamat tidur", "met tidur", "good morning", "good afternoon",
		"good evening", "good night", "gn", "gm", "pagi bro",
		"pagi kak", "malam bro", "malem", "malam semua", "pagi semua",
		"permisi", "punten", "numpang lewat", "nyapa aja", "cek ombak",
		"yo", "yoo", "hola", "helo", "haloo",

		// --- Sapaan Khas Daerah & Tongkrongan (30 item) ---
		"coy", "bre", "bray", "sob", "bestie",
		"besti", "sist", "sis", "neng", "akang",
		"aa", "teteh", "uda", "uni", "sam",
		"rek", "dulur", "bosku", "bosq", "pakbos",
		"kawan", "temen", "guys semua", "all", "semuanya",
		"min", "om", "tante", "banget nih", "wess",

		// --- Tanya Kabar & Basa-basi Kondisi (40 item) ---
		"kabar gimana", "kabar baik", "gimana kabar", "baik baik aja", "baik-baik aja",
		"sehat sehat", "sehat selalu", "sehat kan", "sehat bro", "aman kan",
		"aman ga", "aman gak", "aman bro", "lancar kan", "lancar jaya",
		"lagi sibuk ga", "lagi sibuk gak", "sibuk ga", "sibuk gak", "gangga ga",
		"ganggu ga", "ganggu gak", "lagi free ga", "lagi free gak", "free ga",
		"lagi di luar", "lagi di rumah", "di rumah aja", "lagi di jalan", "udah nyampe",
		"dah nyampe", "udah sampai", "sudah sampai", "udah pulang", "dah pulang",
		"hati-hati", "ati-ati", "tiati", "jurnal santai", "cuaca panas",

		// --- Tanya Aktivitas, Waktu & Makan (35 item) ---
		"lg apa", "lg ngapain", "lagi bikin apa", "ngapain aja", "habis ngapain",
		"mau kemana", "mau ke mana", "kemana nih", "kapan nih", "gimana nih",
		"udah mandi", "dah mandi", "belum mandi", "makan apa", "lagi makan",
		"makan dulu", "minum dulu", "tidur dulu", "bobok", "bobo",
		"udah ngantuk", "ngantuk banget", "begadang", "masih bangun", "belum ngantuk",
		"baru bangun", "baru melek", "baru pulang", "baru nyampe", "lagi rebahan",
		"rebahan", "gabut parah", "gabut banget", "bosan", "bosen banget",

		// --- Respon Iya / Tidak / Setuju / Netral (45 item) ---
		"ok deh", "oke deh", "oke siap", "ok siap", "sip deh",
		"siap deh", "siap bos", "siap laksanakan", "siaap", "siip",
		"sipp", "oki", "okie", "okeyy", "okee",
		"baik", "baiklah", "baik kak", "baik pak", "baik bu",
		"iyaa", "iyap", "iya nih", "iyess", "yes",
		"yeah", "yep", "nah iya", "bener", "beneran",
		"betul", "benar", "setuju", "noted", "oke noted",
		"paham", "ngerti", "oke paham", "sip paham", "oh gitu",
		"oalah", "oalaah", "owalah", "kirain", "hmm",

		// --- Respon Penolakan Ringan, Ragu & Santai (35 item) ---
		"gak", "ga", "nggak", "enggak", "gak jadi",
		"ga jadi", "gak papa", "ga papa", "gpp", "gapapa",
		"tidak apa-apa", "santuy", "santai", "santai aja", "kalem",
		"chill", "bebas", "terserah", "ikut aja", "gampang",
		"gampang lah", "liat nanti", "lihat nanti", "nanti ya", "ntar ya",
		"bentar", "bentar ya", "tunggu bentar", "sebentar", "brb",
		"otw", "on the way", "meluncur", "cus", "cuss",

		// --- Ekspresi Kaget, Kagum, Simpati Ringan & Reaksi (45 item) ---
		"wah", "waah", "wih", "widih", "buset",
		"anjir", "anjay", "astaga", "ya ampun", "waduh",
		"wadidaw", "gila sih", "gokil", "asik", "asyik",
		"mantul", "mantap jiwa", "keren banget", "kece", "bagus deh",
		"bagus banget", "lucu", "lucu banget", "gemes", "gemas",
		"kocak", "ngakak", "receh", "garing", "serius?",
		"seriusan", "masa sih", "yang bener", "bener nih", "sungguhan",
		"ciyus", "bohong ah", "ngibul", "lebay", "alay",
		"parah", "parah banget", "parah sih", "sadis", "sangar",

		// --- Tawa, Candaan & Guyonan Ringan (40 item) ---
		"wkwkwkwk", "wkwwk", "wkw", "wkwkw", "hahahaha",
		"hehehe", "hihi", "hihihi", "xixixi", "heheh",
		"kwkwk", "ckck", "awokawok", "awikwok", "ngakak banget",
		"ngakak parah", "ketawa", "lmao banget", "rofl", "jokes",
		"joke", "just kidding", "jk", "canda doang", "canda bro",
		"cuma becanda", "cuma bercanda", "bercanda", "jangan baper", "baperan",
		"santap", "gaspol", "gaskeun lah", "skuy", "yuhu",
		"yuhuu", "cie", "ciee", "cieee", "asek",

		// --- Ucapan Terima Kasih, Maaf & Penutup Obrolan (45 item) ---
		"makasih ya", "makasih banyak", "terima kasih", "terima kasih banyak", "tq",
		"thx", "tysm", "ty", "makasi", "mksh",
		"nuhun", "hatur nuhun", "suwun", "matur nuwun", "sama sama",
		"yoii", "masama", "maaf", "maaf ya", "sori",
		"sorry", "my bad", "maapin", "punten ya", "salah kirim",
		"typo", "kepencet", "dadah", "bye", "bye bye",
		"babay", "see you", "see u", "cu", "duluan",
		"duluan ya", "pamit", "pamit dulu", "cabut", "cabut dulu",
		"off dulu", "tidur duluan", "lanjut besok", "besok lagi", "sampai nanti",

		// --- Ajakan Ringan, Kabar Cuaca & Obrolan Tanpa Tujuan (45 item) ---
		"main ke sini", "mampir yuk", "mampir sini", "keluar yuk", "cari angin",
		"jajan yuk", "beli makan", "makan yuk", "sarapan yuk", "ngemil",
		"laper", "lapar", "laper nih", "haus", "haus nih",
		"panas banget", "gerah", "dingin banget", "hujan", "hujan deras",
		"gerimis", "mendung", "banjir", "macet", "macet parah",
		"sinyal jelek", "lag", "lemot", "hp lowbat", "lowbat",
		"cas dulu", "ngecas", "baru buka wa", "baru pegang hp", "cek notif",
		"slow respon", "fast respon", "kangen", "miss u", "apa aja",
		"bebas deh", "iya iya", "siap siap", "aman aman", "okeoke",
	},
}

var UrgencyKeyword = map[string][]string{
	// URGENT — 300 item (desakan waktu, krisis/keselamatan, ancaman, jatuh tempo hari ini, gagal transaksi)
	models_enums.Urgent: {
		"urgent", "urgent!!", "darurat", "emergency", "buruan",
		"buru-buru", "cepetan", "cepetan!", "sekarang", "sekarang juga",
		"detik ini", "hari ini", "jatuh tempo hari ini", "deadline hari ini", "batas akhir hari ini",
		"sumpah banget", "sumpah demi apa", "gawat", "kritis", "bahaya",
		"tolong", "tolongin", "butuh bantuan", "sos", "mayday",
		"kebakaran", "kecelakaan", "tabrakan", "kdrt", "dipukuli",
		"diancam", "ancaman", "teror", "diculik", "culik",
		"bunuh diri", "pengen mati", "mau mengakhiri hidup", "nyakitin diri", "self harm",
		"gak kuat lagi", "ga kuat lagi", "di ujung", "overdosis", "masuk igd",
		"ke ugd", "rumah sakit", "pendarahan", "pingsan", "sesak napas",
		"transfer gagal", "transaksi gagal", "pembayaran gagal", "saldo terpotong", "salah transfer",
		"salah tf", "rekening diblokir", "akun diblokir", "kartu diblokir", "diretas",
		"hacked", "otp bocor", "penipuan", "diperas", "sebar foto",
		"sebar data", "doxing", "dc datang", "tagih paksa", "kirim duit sekarang",
		"bayar sekarang", "harus dibayar hari ini", "ditagih hari ini", "terakhir hari ini", "jam terakhir",
		"beberapa menit lagi", "1 jam lagi", "segera", "secepatnya", "asap",
		"ngerem", "nyasar", "ban bocor", "mogok", "kunci ketinggalan",
		"terkunci", "kehabisan bensin", "kebanjiran", "banjir masuk", "gempa",
		"rapat sekarang", "meeting sekarang", "zoom sekarang", "dipanggil bos", "dipanggil atasan",
		"server down", "production down", "error parah", "incident", "hotfix",
		"belum masuk", "dana belum masuk", "cek sekarang", "balas cepat", "fast respon",
		"respon cepat", "jangan telat", "telat dikit", "hampir telat", "udah telat",
		"ketinggalan", "batal mendadak", "mendadak", "ngebut", "kejar waktu",
		"wajib hari ini", "kudu hari ini", "musti hari ini", "akhir sesi", "closing hari ini",
		"tagihan jatuh tempo", "denda berjalan", "terblokir", "suspend", "mati total",
		"listrik mati", "korslet", "bau gosong", "bocor pipa", "maling",
		"kemalingan", "kecopetan", "kehilangan hp", "dompet hilang", "ktp hilang",
		"stnk hilang", "motor hilang", "mobil hilang", "anak hilang", "nyariin",
		"dicariin", "di mana lu", "posisi lu", "angkat telepon", "jawab telpon",
		"angkat wa", "buka wa", "liat chat", "cek wa", "cek hp",
		"sumpah ini", "parah banget ini", "panik", "panik banget", "parno banget",
		"mendesak", "sangat mendesak", "prioritas utama", "p1", "sev 1",
		"sev1", "blocker", "kritis banget", "rusak total", "jebol",
		"bocoran", "gagal bayar", "galbay", "telat bayar", "overdue",
		"expired hari ini", "hangus hari ini", "kuota habis", "token habis", "mati lampu",
		"air mati", "internet mati", "putus koneksi", "down total", "crash",
		"data hilang", "file korup", "kehapus", "terhapus", "gak sengaja kirim",
		"salah kirim", "tarik ulur", "konfirmasi segera", "verifikasi segera", "blokir kartu",
		"lapor polisi", "polisi", "ambulans", "damkar", "sar",
		"tolong banget", "please help", "help me", "right now", "immediately",
		"urgent pls", "cepat ya", "cepet ya", "buru ya", "gas sekarang",
		"cek mutasi sekarang", "mutasi mencurigakan", "debit mencurigakan", "transaksi aneh", "bukan saya",
		"bukan gw", "bukan aku", "kena tipu", "ketipu", "scam",
		"ancaman nyata", "ancam bunuh", "ancam keluarga", "bakar rumah", "rusak barang",
		"tagih sekarang", "bayar atau", "kirim atau", "kalau gak bayar", "kalau gak tf",
		"limit habis", "gagal login", "akun bermasalah", "bantuan darurat", "butuh darah",
		"donor darah", "kritis di jalan", "kecelakaan di jalan", "tabrak lari", "ditabrak",
		"terjebak", "luka parah", "berdarah", "sesak banget", "asma kambuh",
		"jantung", "stroke", "kejang", "keracunan", "overdose",
		"ditahan", "ditangkap", "diamankan", "sidang hari ini", "ujian hari ini",
		"uas hari ini", "uts hari ini", "presentasi hari ini", "demo hari ini", "deploy hari ini",
		"rilis hari ini", "cut-off hari ini", "cutoff hari ini", "tutup buku hari ini", "rekap hari ini",
		"uang kurang", "kurang bayar sekarang", "kurang tf", "tagihan menumpuk", "surat panggilan",
		"somasi", "peringatan keras", "final warning", "peringatan terakhir", "last warning",
		"batas waktu", "waktu habis", "hampir habis", "sisa 5 menit", "sisa 10 menit",
		"sisa 1 jam", "ngejar kereta", "ngejar pesawat", "ngejar bus", "boarding",
		"check in ditutup", "pintu ditutup", "ruang sidang", "antrean habis", "kuota penuh",
		"jangan diabaikan", "wajib dibaca", "wajib respon", "tolong dicek", "cek urgent",
		"prioritas tinggi", "high priority", "critical", "fatal", "darurat banget",
		"kondisi darurat", "situasi darurat", "ada masalah besar", "masalah serius", "gawat darurat",
	},

	// PENTING — 300 item (perlu dibaca/dicatat/ditindaklanjuti, tidak harus detik ini)
	models_enums.Penting: {
		"penting", "info penting", "catatan penting", "perlu dicatat", "perlu dibaca",
		"konfirmasi", "perlu konfirmasi", "menunggu konfirmasi", "approval", "butuh acc",
		"acc", "tanda tangan", "ttd", "review", "feedback",
		"revisi", "update progress", "progress", "laporan", "report",
		"jadwal", "jadwal rapat", "jadwal kuliah", "jadwal shift", "agenda",
		"undangan", "meeting", "rapat", "briefing", "evaluasi",
		"deadline", "tenggat", "due date", "minggu depan", "besok",
		"lusa", "bulan ini", "tagihan", "invoice", "faktur",
		"kwitansi", "kuitansi", "struk", "nota", "bukti transfer",
		"bukti tf", "bukti bayar", "transfer masuk", "dana masuk", "transfer berhasil",
		"pembayaran sukses", "pembayaran diterima", "lunas", "pelunasan", "reimburse",
		"reimbursement", "gaji", "slip gaji", "honor", "fee proyek",
		"dp", "cicilan", "angsuran", "sewa", "kontrakan",
		"kos", "iuran", "bpjs", "pajak", "pbb",
		"stnk", "npwp", "ktp", "kk", "ijazah",
		"transkrip", "sertifikat", "surat resmi", "mou", "kontrak",
		"nda", "proposal", "dokumen", "file penting", "arsip",
		"backup", "rekapan", "rekap", "mutasi", "saldo",
		"utang", "hutang", "piutang", "patungan", "split bill",
		"kas", "uang kas", "jatuh tempo", "tempo", "perpanjangan",
		"langganan", "subscription", "tiket", "booking", "reservasi",
		"pesawat", "kereta", "hotel", "passport", "paspor",
		"visa", "izin", "cuti", "sakit", "surat dokter",
		"rekam medis", "hasil lab", "resep dokter", "kontrol", "vaksin",
		"konsultasi", "dospem", "bimbingan", "skripsi", "tesis",
		"sempro", "semhas", "sidang", "uts", "uas",
		"ujian", "praktikum", "tugas kuliah", "nilai", "krs",
		"beasiswa", "wawancara", "interview", "offering", "kontrak kerja",
		"onboarding", "kpi", "okr", "target", "rencana",
		"roadmap", "keputusan", "kesepakatan", "deal", "penawaran",
		"klien", "client", "vendor", "supplier", "partner",
		"proyek", "project", "tiket tugas", "issue", "bug",
		"rilis", "release", "deploy", "migrasi", "dokumentasi",
		"notulen", "kesimpulan", "arahan", "instruksi", "catatan rapat",
		"curhat", "sedih", "kecewa", "stres", "stress",
		"cemas", "anxiety", "overthinking", "galau", "patah hati",
		"berantem", "konflik", "masalah keluarga", "burnout", "depresi",
		"kesepian", "minder", "insecure", "trauma", "butuh teman",
		"dengerin gw", "pengen cerita", "mohon perhatian", "tolong diingat", "jangan lupa",
		"reminder", "pengingat", "follow up", "fu", "tindak lanjut",
		"cek ulang", "verifikasi", "validasi", "audit", "koreksi",
		"perbaikan", "penyesuaian", "perubahan jadwal", "reschedule", "undurkan",
		"dipindahkan", "alamat pengiriman", "resi", "pengiriman", "paket tiba",
		"diterima", "komplain", "keluhan", "retur", "refund",
		"garansi", "klaim", "asuransi", "polis", "premi",
		"bank", "rekening", "norek", "va", "qris",
		"administrasi", "pendaftaran", "registrasi", "verifikasi data", "formulir",
		"pengumuman", "edaran", "kebijakan", "aturan baru", "peraturan",
		"sop", "panduan", "prosedur", "izin akses", "akun",
		"password", "keamanan", "notifikasi resmi", "tagihan listrik", "tagihan air",
		"tagihan internet", "wifi", "token listrik", "pulsa", "paket data",
		"uang sekolah", "spp", "ukt", "wisuda", "yudisium",
		"sidang skripsi", "revisi dosen", "komentar pembimbing", "catatan klien", "brief klien",
		"pitch", "presentasi", "deck", "materi", "silabus",
		"kurikulum", "absensi", "rekap absen", "lembur", "shift",
		"penugasan", "delegasi", "handover", "serah terima", "berita acara",
		"spj", "rab", "anggaran", "budget", "cashflow",
		"neraca", "laba rugi", "pajak bulanan", "spt", "e-filling",
		"perizinan", "nib", "legalitas", "notaris", "akta",
		"warisan", "keluarga", "acara keluarga", "nikahan", "lamaran",
	},

	// BIASA_SAJA — 300 item (obrolan normal, basa-basi, tanya kabar/posisi, aktivitas santai tanpa tekanan)
	models_enums.BiasaSaja: {
		"halo", "hai", "hi", "hey", "hei",
		"assalamualaikum", "waalaikumsalam", "salam", "selamat pagi", "selamat siang",
		"selamat sore", "selamat malam", "selamat tidur", "pagi", "siang",
		"sore", "malam", "met pagi", "met siang", "met sore",
		"met malam", "good morning", "good afternoon", "good evening", "good night",
		"apa kabar", "gimana kabarnya", "kabar gimana", "kabar baik", "gimana kabar",
		"baik baik aja", "baik-baik aja", "sehat?", "sehat sehat", "sehat selalu",
		"lagi apa", "lagi ngapain", "ngapain", "lg apa", "lg ngapain",
		"lagi bikin apa", "ngapain aja", "habis ngapain", "dimana", "di mana",
		"posisi", "lagi di luar", "lagi di rumah", "di rumah aja", "lagi di jalan",
		"udah nyampe", "dah nyampe", "udah sampai", "sudah sampai", "udah pulang",
		"dah pulang", "udah makan", "dah makan", "udah mandi", "dah mandi",
		"udah bangun", "udah tidur", "belum tidur", "belum mandi", "makan apa",
		"lagi makan", "makan dulu", "minum dulu", "tidur dulu", "bobok",
		"bobo", "ngantuk", "begadang", "baru bangun", "baru pulang",
		"lagi santai", "lagi rebahan", "rebahan", "santuy", "santai",
		"santai aja", "kalem", "chill", "nyapa aja", "cek ombak",
		"permisi", "punten", "numpang lewat", "gimana nih", "kapan nih",
		"mau kemana", "mau ke mana", "kemana nih", "hati-hati", "ati-ati",
		"tiati", "cuaca panas", "gerah", "dingin banget", "hujan",
		"hujan deras", "gerimis", "mendung", "macet", "macet parah",
		"sinyal jelek", "lemot", "hp lowbat", "lowbat", "cas dulu",
		"ngecas", "baru buka wa", "baru pegang hp", "cek notif", "slow respon",
		"fast respon", "kangen", "miss u", "nongkrong", "hangout",
		"main yuk", "makan bareng", "ngopi yuk", "ngopi", "ngafe",
		"kulineran", "jalan jalan", "jalan-jalan", "piknik", "healing",
		"refreshing", "liburan", "staycation", "touring", "sunmori",
		"gowes", "sepedaan", "mabar", "push rank", "nonton",
		"nobar", "bioskop", "karaoke", "musik", "film",
		"anime", "manga", "manhwa", "webtoon", "drakor",
		"game", "gaming", "cerita", "obrolan", "diskusi ringan",
		"ngobrol", "sharing", "curcol", "opini", "pendapat",
		"rekomendasi", "saran", "ide", "tanya dong", "mau nanya",
		"boleh nanya", "info dong", "gimana menurutmu", "menurut lu", "menurut kamu",
		"setuju sih", "bener juga", "masuk akal", "iya juga", "kirain",
		"oh gitu", "oalah", "owalah", "lumayan", "boleh juga",
		"keren", "bagus", "mantap", "asik", "asyik",
		"seru", "lucu", "unik", "menarik", "suka banget",
		"nggak papa", "ga papa", "gpp", "gapapa", "bebas",
		"terserah", "ikut aja", "gampang", "nanti ya", "ntar ya",
		"bentar ya", "tunggu bentar", "otw", "on the way", "meluncur",
		"cus", "cuss", "sampai ketemu", "see you", "see u",
		"lanjut besok", "besok lagi", "sampai nanti", "tidur duluan", "off dulu",
		"pamit dulu", "duluan ya", "salam buat", "titip salam", "kabar kabari",
		"kabarin ya", "jangan lupa makan", "jangan lupa tidur", "jaga kesehatan", "semangat ya",
		"semangat bro", "semangat kak", "good luck", "sukses ya", "selamat ya",
		"hbd", "selamat ulang tahun", "barakallah", "amin", "aamiin",
		"sama-sama", "sama sama", "masama", "sami-sami", "sami sami",
		"nuhun", "hatur nuhun", "suwun", "matur nuwun", "maaf ya",
		"sori ya", "sorry ya", "typo", "kepencet", "salah kirim",
		"lagi di kampus", "lagi di kantor", "lagi di kelas", "lagi di lab", "lagi di toko",
		"lagi di warung", "lagi di kafe", "lagi di masjid", "lagi di pasar", "lagi di stasiun",
		"lagi di terminal", "lagi di bandara", "lagi nunggu", "lagi antre", "lagi istirahat",
		"jam istirahat", "break", "sarapan", "makan siang", "makan malam",
		"ngemil", "laper", "lapar", "haus", "ngopi dulu",
		"teh manis", "kopi hitam", "es teh", "gorengan", "mie instan",
		"album baru", "lagu baru", "trailer baru", "berita bola", "skor bola",
		"hasil pertandingan", "jadwal bola", "klasemen", "f1", "motogp",
		"cuaca hari ini", "minggu ini", "weekend", "akhir pekan", "hari libur",
		"tanggal merah", "cuti bersama", "rencana liburan", "foto lama", "throwback",
		"tbt", "kenangan", "nostalgia", "zaman dulu", "waktu kecil",
		"teman lama", "reuni", "kumpul", "silaturahmi", "silaturahim",
		"apa aja", "bebas deh", "aman aja", "aman kok", "lancar kok",
		"baik kok", "sehat kok", "semoga lancar", "semoga sukses", "semoga sehat",
		"hati-hati ya", "selamat jalan", "selamat sampai tujuan", "kabari kalau sampai", "kabarin kalo nyampe",
		"lagi mikir", "lagi baca", "lagi dengerin lagu", "lagi nonton", "lagi main",
		"lagi belajar", "lagi nugas", "lagi ngerjain", "lagi beres-beres", "lagi nyuci",
		"lagi masak", "lagi mandi", "lagi siap-siap", "hampir siap", "udah siap",
		"belum siap", "nunggu jemputan", "nunggu ojol", "nunggu grab", "nunggu gojek",
		"naik kereta", "naik bus", "naik motor", "naik mobil", "naik angkot",
		"di tol", "keluar tol", "rest area", "spbu", "isi bensin",
		"cuci motor", "cuci mobil", "potong rambut", "cukur", "nyalon",
		"nongki", "cafe hopping", "me time", "self reward", "mampir",
		"mampir yuk", "keluar yuk", "cari angin", "jajan yuk", "sarapan yuk",
		"kopdar", "gathering", "baksos", "pengajian", "kajian",
		"tes", "test", "ping", "cek", "halo semua",
		"pagi semua", "malam semua", "gimana kabarmu", "apa kabarnya nih", "sehatkah",
		"lagi di mana nih", "udah pada bangun", "udah pada makan", "udah pada tidur", "salam kenal",
		"kenalin", "nama gw", "nama aku", "asal mana", "jurusan apa",
		"angkatan berapa", "tinggal dimana", "kerja dimana", "kuliah dimana", "hobi apa",
		"suka apa", "lagi sibuk apa", "kabar terbaru", "ada apa nih", "ada cerita apa",
		"gimana harinya", "hari ini gimana", "semoga harinya menyenangkan", "have a nice day", "take care",
		"catch you later", "talk soon", "brb", "afk", "g2g",
	},

	// TIDAK_PENTING — 300 item (spam, iklan/promo, penipuan/phishing, balasan singkat, kosong/tidak jelas)
	models_enums.TidakPenting: {
		"p", "pp", "ppp", "pppp", "ok",
		"oke", "okey", "okee", "okie", "oki",
		"sip", "siap", "siaap", "siip", "sipp",
		"yoi", "yoii", "iya", "ya", "yup",
		"yap", "yes", "yeah", "yep", "oh",
		"ohh", "ooh", "hm", "hmm", "hmmm",
		"wkwk", "wkwkwk", "wkwkwkwk", "wkwwk", "wkw",
		"haha", "hahaha", "hahahaha", "hehe", "hehehe",
		"hihi", "xixi", "kwkw", "lol", "lmao",
		"rofl", "ckck", "awokawok", "awikwok", "👍",
		"👌", "🙏", "😂", "🤣", "🙂",
		"slot", "slot gacor", "gacor", "maxwin", "jp paus",
		"jackpot", "scatter", "zeus", "olympus", "pragmatic",
		"judi online", "judol", "togel", "toto", "bandar",
		"agen bola", "parlay", "deposit murah", "depo", "withdraw",
		"link gacor", "rtp live", "bocoran rtp", "slot88", "slot777",
		"mahjong ways", "starlight princess", "sweet bonanza", "joker123", "sbobet",
		"pinjol", "pinjaman online", "pinjol ilegal", "dana cepat", "cair cepat",
		"tanpa agunan", "tanpa jaminan", "tanpa bi checking", "ktp cair", "gestun",
		"menang hadiah", "selamat anda menang", "pemenang undian", "hadiah uang", "hadiah mobil",
		"undian berhadiah", "giveaway palsu", "klaim hadiah", "ambil hadiah", "voucher gratis",
		"saldo gratis", "transfer gratis", "kuota gratis", "bansos cair", "bantuan pemerintah",
		"subsidi pemerintah", "klik link", "link ini", "tautan berikut", "verifikasi sekarang",
		"akun dibekukan", "akun terblokir", "aktivitas mencurigakan", "konfirmasi sekarang", "update data",
		"login ulang", "reset password", "kode otp", "kirim otp", "minta otp",
		"jangan bagikan otp", "kode verifikasi", "kirim pin", "minta pin", "nomor cvv",
		"kode cvv", "masukkan password", "undangan.apk", "resi.apk", "surat.apk",
		"tilang.apk", "tagihan.apk", "file apk", "install apk", "unduh aplikasi",
		"download file", "cek resi apk", "foto paket", "surat tilang", "kurir paket",
		"terbatas hari ini", "promo terbatas", "diskon gila", "cuci gudang", "flash sale",
		"penawaran spesial", "broadcast", "sebarkan pesan", "forward pesan", "pesan berantai",
		"investasi bodong", "profit pasti", "auto cuan", "kerja paruh waktu", "like subscribe dibayar",
		"penghasilan tambahan", "lowongan klik link", "selamat terpilih", "nomor terpilih", "anda beruntung",
		"pemenang giveaway", "hadiah jutaan", "hadiah emas", "hadiah motor", "hadiah hp",
		"hadiah iphone", "iphone gratis", "uang tunai gratis", "saldo dana gratis", "dana kaget palsu",
		"thr gratis", "kode redeem gratis", "diamond gratis", "pulsa gratis", "token listrik gratis",
		"subsidi bbm", "blt cair", "bansos 2026", "daftar bansos", "cek penerima bansos",
		"titip dana", "trading otomatis", "robot trading", "profit harian", "cuan harian",
		"modal kecil untung besar", "tanpa risiko", "anti rugi", "jaminan profit", "money game",
		"skema ponzi", "crypto gratis", "airdrop palsu", "group sinyal", "grup vip",
		"kerja dari rumah dibayar", "dibayar per like", "dibayar per klik", "tugas mudah dibayar", "misi berbayar",
		"diskon 90%", "diskon hingga", "murah banget", "harga miring", "cuci gudang pabrik",
		"obral besar", "promo spesial", "promo hari ini", "iklan massal", "chat sekarang",
		"hubungi admin sekarang", "daftar sekarang juga", "sebarkan ke grup", "teruskan pesan ini", "kirim ke 10 orang",
		"jangan berhenti di anda", "info penting sebarkan", "wajib sebarkan", "obat kuat", "pelangsing instan",
		"shortlink", "bit.ly", "tinyurl", "link alternatif", "pola gacor",
		"bonus new member", "bonus deposit", "depo 10k", "depo 25k", "wd cepat",
		"pinjam cair", "langsung cair", "cair 5 menit", "pinjaman kilat", "modal ktp",
		"cukup ktp", "tarik tunai limit", "jasa hapus bi checking", "jasa galbay", "paylater cair",
		"tarif transaksi baru", "perubahan tarif", "biaya admin baru", "biaya bulanan", "formulir pembatalan",
		"kartu kadaluarsa", "blokir sementara", "akun ditangguhkan", "perangkat baru", "akses tidak sah",
		"verifikasi ktp", "verifikasi wajah", "sebutkan kode", "kode rahasia", "password sementara",
		"undangan pernikahan.apk", "undangan nikah.apk", "paket.apk", "kurir.apk", "e-tilang.apk",
		"pajak.apk", "bpjs.apk", "invoice.apk", "nota.apk", "lamaran.apk",
		"cek foto paket", "lihat foto paket", "buka file", "buka lampiran", "install sekarang",
		"aplikasi resmi", "update aplikasi", "pdf palsu", "denda tilang", "bayar tilang",
		"surat pajak", "cek surat", "foto resi", "spam", "iklan",
		"promo", "promosi", "diskon", "voucher", "cashback palsu",
		"kupon", "undian", "lotre", "lottery", "sweepstakes",
		"affiliasi", "referral", "kode referral", "join grup", "gabung sekarang",
		"klik di sini", "tap di sini", "buka tautan", "link pendaftaran", "daftar gratis",
		"konsultasi gratis", "cek gratis", "trial gratis", "demo gratis", "paket hemat",
		"harga promo", "harga coret", "stok menipis", "tersisa 1", "terbatas",
		"buruan klaim", "jangan lewatkan", "khusus hari ini", "berlaku hari ini", "periode terbatas",
		"pesan otomatis", "auto reply", "bot wa", "broadcast wa", "blast wa",
		"sebar luas", "viralin", "bantu share", "tolong share", "copas",
		"copy paste", "hoaks", "hoax", "fitnah", "berita palsu",
		"nggak jelas", "ga jelas", "gak jelas", "random", "asal kirim",
		"salah room", "salah chat", "nyasar", "bot", "test aja",
		"tes aja", "coba aja", "cuma ngecek", "cek aja", "gabut doang",
		"iseng", "iseng aja", "krik", "krik krik", "sepik",
		"halu", "ngawur", "ngaco", "absurd", "skip",
		"next", "pass", "done", "noted", "oke noted",
		"siap noted", "mantul", "mantap jiwa", "gg", "ggs",
		"afk", "brb", "bye", "dadah", "babay",
		"...", "..", ".", "???", "!!!",
		"---", "___", "~~~", "///", "??",
		"!!", "??!", "!?!", "xxxx", "zzzz",
		"asdf", "qwerty", "123", "1234", "000",
		"null", "undefined", "nan", "empty", "kosong",
		"tidak ada", "no reply", "n/a", "none", "blank",
	},
}

type msgSymbol struct {
	category string
	token    string
}

type msgIndex struct {
	phrases       map[string][]string // frasa huruf/angka (juga .apk, bit.ly, m-banking)
	strictPhrases map[string][]string // frasa dengan tanda baca bermakna (!, %, /)
	emojis        []msgSymbol         // emoji murni, urut terpanjang dulu
	punctOnly     map[string][]string // filler tanda baca murni (..., ???, ., dll)
	digitOnly     map[string][]string // filler angka murni (123, 1234, 000)
	maxPhraseLen  int
	maxStrictLen  int
}

// Prioritas kategori substantif saat skor seri (ChatBiasa jadi default saat semua 0)
var msgChatTypeSubstantivePriority = []string{
	models_enums.ChatAncaman,
	models_enums.ChatSpam,
	models_enums.ChatTransaksional,
	models_enums.ChatCurhat,
	models_enums.ChatPekerjaan,
	models_enums.ChatProductive,
}

// Prioritas urgensi saat skor seri (BiasaSaja jadi default saat semua 0)
var msgUrgencyPriority = []string{
	models_enums.Urgent,
	models_enums.Penting,
	models_enums.BiasaSaja,
	models_enums.TidakPenting,
}

var (
	msgChatTypeIndex msgIndex
	msgUrgencyIndex  msgIndex
)

func init() {
	msgChatTypeIndex = msgBuildIndex(ChatTypeKeyWord)
	msgUrgencyIndex = msgBuildIndex(UrgencyKeyword)
}

func msgAppendUnique(slice []string, item string) []string {
	for _, existing := range slice {
		if existing == item {
			return slice
		}
	}
	return append(slice, item)
}

func msgInspectFlags(s string) (hasLetter, hasDigit bool) {
	for _, r := range s {
		if unicode.IsLetter(r) {
			hasLetter = true
		} else if unicode.IsDigit(r) {
			hasDigit = true
		}
		if hasLetter && hasDigit {
			return true, true
		}
	}
	return hasLetter, hasDigit
}

func msgHasASCIIPunctOrSym(s string) bool {
	for _, r := range s {
		if r < 128 && !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

func msgCleanInvisible(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		// Buang ZWSP/LRM/RLM/BOM, tapi pertahankan ZWJ/ZWNJ untuk emoji gabungan
		if unicode.Is(unicode.Cf, r) && r != '\u200d' && r != '\u200c' {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func msgTokenizeRaw(lower string) []string {
	return strings.FieldsFunc(lower, func(r rune) bool {
		if unicode.IsSpace(r) {
			return true
		}
		switch r {
		case '(', ')', '[', ']', '{', '}', ',', ';', ':', '"', '|', '?', '~':
			return true
		}
		return false
	})
}

func msgTokenizeClean(lower string) []string {
	return strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func msgCleanKey(s string) string {
	return strings.Join(msgTokenizeClean(s), " ")
}

// Padatkan run 3+ huruf kembar jadi 1 huruf ("tolonggg" -> "tolong", "halooo" -> "halo"),
// sambil mempertahankan 2 huruf kembar ("maaf", "tunggu", "okee").
func msgSqueezeRepeats(s string) (string, bool) {
	var prev rune
	run := 0
	changed := false
	for _, r := range s {
		if unicode.IsLetter(r) && r == prev {
			run++
			if run >= 3 {
				changed = true
				break
			}
		} else {
			prev = r
			run = 1
		}
	}
	if !changed {
		return s, false
	}

	var b strings.Builder
	b.Grow(len(s))
	prev = 0
	run = 0
	flush := func() {
		if run == 0 {
			return
		}
		if run == 2 {
			b.WriteRune(prev)
			b.WriteRune(prev)
		} else {
			b.WriteRune(prev)
		}
	}
	for _, r := range s {
		if unicode.IsLetter(r) && r == prev {
			run++
			continue
		}
		flush()
		prev = r
		run = 1
	}
	flush()
	return b.String(), true
}

// Ekstrak satuan mata uang yang nempel di angka (mis. "50rb", "2jt", "rp50000", "rp50rb").
// Sengaja tidak memasukkan "k" agar tidak bentrok dengan "depo 10k" atau "10k followers".
func msgExtractCurrencyUnit(tok string) (string, bool) {
	if len(tok) < 3 {
		return "", false
	}
	if strings.HasPrefix(tok, "rp") {
		rest := tok[2:]
		if rest[0] >= '0' && rest[0] <= '9' {
			i := 0
			for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
				i++
			}
			if i == len(rest) {
				return "rp", true
			}
			switch rest[i:] {
			case "rb", "ribu", "jt", "juta", "idr":
				return "rp", true
			}
		}
		return "", false
	}
	i := 0
	for i < len(tok) && tok[i] >= '0' && tok[i] <= '9' {
		i++
	}
	if i == 0 || i == len(tok) {
		return "", false
	}
	switch tok[i:] {
	case "rb", "ribu", "jt", "juta", "idr":
		return tok[i:], true
	}
	return "", false
}

func msgBuildIndex(dict map[string][]string) msgIndex {
	idx := msgIndex{
		phrases:       make(map[string][]string),
		strictPhrases: make(map[string][]string),
		punctOnly:     make(map[string][]string),
		digitOnly:     make(map[string][]string),
	}
	seenEmoji := make(map[string]struct{})

	for category, keywords := range dict {
		for _, kw := range keywords {
			trimmed := strings.TrimSpace(msgCleanInvisible(strings.ToLower(kw)))
			if trimmed == "" {
				continue
			}

			hasLetter, hasDigit := msgInspectFlags(trimmed)

			// 1. Tanpa huruf & angka -> filler tanda baca murni atau emoji murni
			if !hasLetter && !hasDigit {
				if msgHasASCIIPunctOrSym(trimmed) {
					key := strings.Join(strings.Fields(trimmed), " ")
					idx.punctOnly[key] = msgAppendUnique(idx.punctOnly[key], category)
				} else {
					ekey := category + "\x00" + trimmed
					if _, dup := seenEmoji[ekey]; !dup {
						seenEmoji[ekey] = struct{}{}
						idx.emojis = append(idx.emojis, msgSymbol{
							category: category,
							token:    trimmed,
						})
					}
				}
				continue
			}

			// 2. Angka murni ("123", "1234", "000")
			if !hasLetter && hasDigit {
				idx.digitOnly[trimmed] = msgAppendUnique(idx.digitOnly[trimmed], category)
				continue
			}

			// 3. Frasa bertanda baca bermakna (!, %, /) -> strictPhrases
			if strings.ContainsAny(trimmed, "!%/") {
				toks := msgTokenizeRaw(trimmed)
				if len(toks) == 0 {
					continue
				}
				key := strings.Join(toks, " ")
				idx.strictPhrases[key] = msgAppendUnique(idx.strictPhrases[key], category)
				if len(toks) > idx.maxStrictLen {
					idx.maxStrictLen = len(toks)
				}
				continue
			}

			// 4. Frasa huruf/angka normal (termasuk .apk, bit.ly, m-banking, dll)
			toks := msgTokenizeClean(trimmed)
			if len(toks) == 0 {
				continue
			}
			key := strings.Join(toks, " ")
			idx.phrases[key] = msgAppendUnique(idx.phrases[key], category)
			if len(toks) > idx.maxPhraseLen {
				idx.maxPhraseLen = len(toks)
			}
		}
	}

	sort.Slice(idx.emojis, func(i, j int) bool {
		return len(idx.emojis[i].token) > len(idx.emojis[j].token)
	})

	return idx
}

func msgMatchNgrams(
	phrases map[string][]string,
	maxLen int,
	tokens []string,
	allowSqueeze bool,
	trimDots bool,
	seen map[string]struct{},
	scores map[string]int32,
) {
	if maxLen == 0 || len(tokens) == 0 {
		return
	}

	for i := 0; i < len(tokens); {
		maxCheck := maxLen
		if i+maxCheck > len(tokens) {
			maxCheck = len(tokens) - i
		}

		matchedLen := 0
		var matchedCats []string
		matchedKey := ""

		for l := maxCheck; l >= 1; l-- {
			cand := strings.Join(tokens[i:i+l], " ")
			if trimDots {
				cand = strings.Trim(cand, ".")
			}
			if cats, ok := phrases[cand]; ok {
				matchedLen = l
				matchedCats = cats
				matchedKey = cand
				break
			}
			if allowSqueeze {
				if sq, changed := msgSqueezeRepeats(cand); changed {
					if cats, ok := phrases[sq]; ok {
						matchedLen = l
						matchedCats = cats
						matchedKey = sq
						break
					}
				}
			}
		}

		if matchedLen == 0 {
			i++
			continue
		}

		cleanKey := msgCleanKey(matchedKey)
		weight := int32(matchedLen)
		for _, cat := range matchedCats {
			dedupKey := cat + "\x00" + cleanKey
			if _, dup := seen[dedupKey]; dup {
				continue
			}
			seen[dedupKey] = struct{}{}
			scores[cat] += weight
		}

		i += matchedLen
	}
}

func msgScoreIndex(
	idx msgIndex,
	rawLower string,
	rawTokens []string,
	cleanTokens []string,
	hasLetter bool,
	hasDigit bool,
) map[string]int32 {
	scores := make(map[string]int32)
	seen := make(map[string]struct{})

	// 1. Strict phrases (!, %, /) dulu agar dedup mencegah double-count dengan phrases
	msgMatchNgrams(idx.strictPhrases, idx.maxStrictLen, rawTokens, false, true, seen, scores)

	// 2. Frasa & kata normal (longest-match-first + fallback huruf dipanjangkan)
	msgMatchNgrams(idx.phrases, idx.maxPhraseLen, cleanTokens, true, false, seen, scores)

	// 3. Nominal nempel seperti "50rb", "2jt", "rp50000"
	for _, tok := range cleanTokens {
		if unit, ok := msgExtractCurrencyUnit(tok); ok {
			if cats, exists := idx.phrases[unit]; exists {
				for _, cat := range cats {
					dedupKey := cat + "\x00" + unit
					if _, dup := seen[dedupKey]; dup {
						continue
					}
					seen[dedupKey] = struct{}{}
					scores[cat]++
				}
			}
		}
	}

	// 4. Angka filler murni ("123", "1234", "000") hanya jika pesan tanpa huruf
	if !hasLetter && hasDigit {
		for _, tok := range strings.Fields(rawLower) {
			if cats, ok := idx.digitOnly[tok]; ok {
				for _, cat := range cats {
					dedupKey := cat + "\x00#" + tok
					if _, dup := seen[dedupKey]; dup {
						continue
					}
					seen[dedupKey] = struct{}{}
					scores[cat]++
				}
			}
		}
	}

	// 5. Tanda baca filler murni ("...", ".", "???", "---") hanya jika pesan tanpa huruf & angka
	if !hasLetter && !hasDigit {
		for _, tok := range strings.Fields(rawLower) {
			if cats, ok := idx.punctOnly[tok]; ok {
				for _, cat := range cats {
					dedupKey := cat + "\x00!" + tok
					if _, dup := seen[dedupKey]; dup {
						continue
					}
					seen[dedupKey] = struct{}{}
					scores[cat]++
				}
			}
		}
	}

	// 6. Emoji murni (konsumsi terpanjang dulu, dedup per kategori)
	symText := rawLower
	for _, sym := range idx.emojis {
		if strings.Contains(symText, sym.token) {
			dedupKey := sym.category + "\x00@" + sym.token
			if _, dup := seen[dedupKey]; !dup {
				seen[dedupKey] = struct{}{}
				scores[sym.category]++
			}
			symText = strings.ReplaceAll(symText, sym.token, " ")
		}
	}

	return scores
}

func MessageClassificationOutput(p *string) (tc, u string) {
	if p == nil || strings.TrimSpace(*p) == "" {
		return models_enums.ChatBiasa, models_enums.BiasaSaja
	}

	rawLower := msgCleanInvisible(strings.ToLower(*p))
	if strings.TrimSpace(rawLower) == "" {
		return models_enums.ChatBiasa, models_enums.BiasaSaja
	}

	rawTokens := msgTokenizeRaw(rawLower)
	cleanTokens := msgTokenizeClean(rawLower)
	hasLetter, hasDigit := msgInspectFlags(rawLower)

	chatScores := msgScoreIndex(msgChatTypeIndex, rawLower, rawTokens, cleanTokens, hasLetter, hasDigit)
	urgencyScores := msgScoreIndex(msgUrgencyIndex, rawLower, rawTokens, cleanTokens, hasLetter, hasDigit)

	// 1. Kategori pesan: substantif menang atas filler ChatBiasa; kalau semua 0 -> ChatBiasa
	tc = models_enums.ChatBiasa
	var bestChatScore int32
	for _, cat := range msgChatTypeSubstantivePriority {
		if s := chatScores[cat]; s > bestChatScore {
			bestChatScore = s
			tc = cat
		}
	}

	// 2. Urgensi: skor tertinggi menang; kalau semua 0 -> BiasaSaja
	//    Jika terdeteksi spam dan seri antara Urgent vs TidakPenting -> TidakPenting
	u = models_enums.BiasaSaja
	var bestUrgencyScore int32
	for _, cat := range msgUrgencyPriority {
		if s := urgencyScores[cat]; s > bestUrgencyScore {
			bestUrgencyScore = s
			u = cat
		}
	}
	if tc == models_enums.ChatSpam {
		uUrgent := urgencyScores[models_enums.Urgent]
		uLow := urgencyScores[models_enums.TidakPenting]
		if u == models_enums.Urgent && uLow > 0 && uLow == uUrgent {
			u = models_enums.TidakPenting
		}
	}

	return tc, u
}
