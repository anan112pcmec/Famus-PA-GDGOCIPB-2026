package smart_classification

import (
	"sort"
	"strings"
	"unicode"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"

)

// RelationKeywords menyimpan daftar kata kunci kualifikasi per relation_label.
// Urutan evaluasi disarankan mengikuti First-Match Wins:
// UNKNOWN -> TRANSACTIONAL -> PARTNER -> PRODUCTIVE -> WORK_PARTNER -> FAMILY -> FRIEND (fallback).
var RelationKeywords = map[string][]string{
	// 120 item (whitespace, karakter tak terlihat, tanda baca/simbol, emoji netral non-romantis)

	// 150 item (toko, usaha, jasa, medis, cetak, logistik, CS, bank, tagihan, kos, promo)
	models_enums.RelationTransactional: {
		// --- 150 item lama ---
		"toko", "warung", "olshop", "shop", "store",
		"mart", "minimarket", "supermarket", "official", "official store",
		"boutique", "butik", "distro", "bakery", "roti",
		"cafe", "kafe", "coffee", "kopi", "resto",
		"restoran", "rumah makan", "warteg", "catering", "katering",
		"kuliner", "food", "snack", "cake", "bento",
		"laundry", "londri", "cuci sepatu", "cuci motor", "bengkel",
		"tambal ban", "variasi", "sparepart", "oli", "showroom",
		"dealer", "barbershop", "barber", "pangkas", "salon",
		"spa", "klinik", "apotek", "apotik", "farmasi",
		"medika", "dokter", "dr.", "drg.", "bidan",
		"optik", "percetakan", "print", "printing", "fotokopi",
		"fotocopy", "fotkopi", "sablon", "konveksi", "tailor",
		"penjahit", "konter", "counter", "pulsa", "cell",
		"cellular", "agen", "distributor", "supplier", "vendor",
		"grosir", "eceran", "reseller", "dropship", "merchant",
		"umkm", "freelance", "jasa", "tukang", "teknisi",
		"servis", "service", "reparasi", "ac", "cctv",
		"galon", "depot", "gas", "sayur", "ikan",
		"daging", "buah", "sembako", "ojol", "ojek",
		"driver", "kurir", "ekspedisi", "cargo", "jne",
		"j&t", "sicepat", "anteraja", "pos indonesia", "shopee",
		"tokopedia", "lazada", "gojek", "grab", "cs",
		"customer service", "hotline", "helpdesk", "call center", "bank",
		"bca", "bri", "bni", "mandiri", "otp",
		"tagihan", "pln", "pdam", "bpjs", "telkom",
		"indihome", "token", "listrik", "wifi", "kosan",
		"kontrakan", "ibu kos", "bapak kos", "elektronik", "bangunan",
		"promo", "pre-order", "jual beli", "pt", "cv",
		"ud", "sewa", "rental", "travel", "tiket",

		// --- 150 item tambahan ---
		"kios", "lapak", "outlet", "gerai", "stan",
		"bazaar", "pasar", "swalayan", "indomaret", "alfamart",
		"hypermarket", "marketplace", "blibli", "bukalapak", "tiktok shop",
		"zalora", "warkop", "kedai", "angkringan", "rm padang",
		"bakso", "mie ayam", "seblak", "geprek", "sate",
		"martabak", "bubur", "nasi box", "tumpeng", "dimsum",
		"frozen food", "fashion", "hijab", "gamis", "baju",
		"thrift", "preloved", "sepatu", "tas", "parfum",
		"skincare", "kosmetik", "cosmetic", "makeup", "mua",
		"nail art", "cuci mobil", "carwash", "doorsmeer", "salon mobil",
		"jasa derek", "towing", "onderdil", "knalpot", "biro jasa",
		"velg", "puskesmas", "rumah sakit", "rsud", "dental",
		"laboratorium", "fisioterapi", "pijat", "urut", "bekam",
		"refleksi", "tiki", "wahana", "ninja xpress", "id express",
		"lion parcel", "paxel", "lalamove", "deliveree", "maxim",
		"indrive", "bluebird", "taksi", "shuttle", "spx",
		"logistik", "btn", "bsi", "cimb", "danamon",
		"permata", "jenius", "seabank", "bank jago", "blu",
		"ocbc", "gopay", "ovo", "linkaja", "shopeepay",
		"qris", "biznet", "myrepublic", "first media", "telkomsel",
		"indosat", "by.u", "smartfren", "iconnet", "cbn",
		"asuransi", "leasing", "cicilan", "kredit", "pegadaian",
		"kost", "indekos", "ruko", "properti", "notaris",
		"las", "renovasi", "sedot wc", "pest control", "pipa",
		"tukang kayu", "tukang cat", "tukang ledeng", "tukang bangunan", "arsitek",
		"foto studio", "fotografer", "videografer", "wedding", "dekorasi",
		"hampers", "parcel", "florist", "buket", "souvenir",
		"petshop", "grooming", "bimbel", "kursus", "les",
		"admin toko", "admin olshop", "admin cs", "kasir", "billing",
		"invoice", "payment", "booking", "order", "katalog",
	},

	// 300 item (teks/emotikon romantis + 40 emoji hati/ciuman/cincin/bunga)
	models_enums.RelationPartner: {
		// --- 145 item lama ---
		"suami", "istri", "suamiku", "istriku", "bojo",
		"bojoku", "pasangan", "pasanganku", "pasutri", "hubby",
		"wifey", "husband", "wife", "hubs", "my husband",
		"my wife", "pacar", "pacarku", "doi", "gebetan",
		"tunangan", "tunanganku", "calon suami", "calon istri", "my partner",
		"fiance", "fiancee", "bf", "gf", "boyfriend",
		"girlfriend", "my bf", "my gf", "my man", "my girl",
		"sayang", "sayangku", "syg", "sygku", "ayang",
		"ayangku", "ayank", "yank", "yng", "ayg",
		"beb", "bebe", "bebeb", "babe", "baby",
		"bebs", "bebeku", "honey", "hun", "hunny",
		"love", "my love", "my baby", "loves", "lover",
		"mylove", "my bae", "my luv", "luv", "lope",
		"lope lope", "lopelope", "lopyu", "love you", "i love you",
		"ily", "cinta", "cintaku", "kekasih", "kekasihku",
		"kesayangan", "kesayanganku", "beloved", "darling", "my darling",
		"sweetheart", "sweetie", "bae", "boo", "hubbyku",
		"wifeyku", "my hubby", "my wifey", "soulmate", "my soulmate",
		"jodoh", "jodohku", "imamku", "bidadariku", "belahan jiwa",
		"teman hidup", "pendamping hidup", "calon imam", "calon makmum", "calon pengantin",
		"xoxo", "muah", "mwah", "kiss", "<3",
		"❤️", "❤", "♥️", "♥", "💕",
		"💖", "💗", "💓", "💞", "💘",
		"💝", "💟", "❣️", "❣", "❤️‍🔥",
		"🩷", "🧡", "💛", "💚", "💙",
		"💜", "🤍", "🖤", "🤎", "🩵",
		"😍", "🥰", "😘", "😚", "😙",
		"😗", "😻", "😽", "💋", "💌",
		"💍", "💑", "💏", "🫶", "🌹",

		// --- 155 item tambahan ---
		"bini", "biniku", "lakiku", "misua", "garwa",
		"zauji", "zaujati", "zawji", "zawjati", "halalku",
		"pasangan hidup", "partner hidup", "temen hidup", "calon manten", "mantenku",
		"calon suamiku", "calon istriku", "calon bini", "calon laki", "pengantinku",
		"fiancé", "fiancée", "betrothed", "spouse", "my spouse",
		"better half", "other half", "significant other", "future hubby", "future wifey",
		"future husband", "future wife", "my forever", "forever mine", "my everything",
		"my universe", "my world", "my heart", "my home", "my peace",
		"my angel", "my queen", "my king", "my prince", "my princess",
		"my person", "my only one", "the one", "my one and only", "my favorite",
		"my favourite", "my sunshine", "my moonlight", "my starlight", "my happiness",
		"my lifeline", "my honey", "my boo", "my sweet", "my dear",
		"my babe", "my guy", "my boy", "my woman", "my lady",
		"my beau", "my crush", "crush", "crushku", "si dia",
		"yayang", "yayangku", "yangku", "syang", "syangku",
		"syaang", "sayanggg", "ayangg", "ayanggg", "byy",
		"bebyy", "bebby", "bebii", "bebi", "beib",
		"bby", "hny", "honney", "honeyku", "honey bunny",
		"lovey", "lovey dovey", "loveyou", "iloveyou", "lopyuu",
		"lop yu", "luv u", "luv you", "love u", "i love u",
		"i luv u", "i luv you", "ily sm", "ilysm", "love of my life",
		"loml", "mwaa", "muach", "kisses", "pujaan hati",
		"tambatan hati", "penghuni hati", "rinduku", "manjaku", "gemesku",
		"cintanya aku", "sayangnya aku", "pacarnya aku", "calonku", "dambaan",
		"dambaanku", "bucin", "bucinku", "ayang beb", "ayank beb",
		"kabogoh", "kabogohku", "beubeureuh", "tresnaku", "duniaku",
		"habibi", "habibti", "jagiya", "yeobo", "chagiya",
		"saranghae", "aishiteru", "mi amor", "mon amour", "ma cherie",
		"cutiepie", "pookie", "booboo", "honeybear", "sugarplum",
		"wifie", "hubbie", "bfku", "gfku", "nyonyaku",
		"my sweetheart", "my sweetie", "♡", "❥", "<33",
	},

	// 110 item (bos, C-level, manajemen, lead, kepala divisi, supervisi, dosen/pembina/guru)
	models_enums.RelationProductive: {
		// --- Coaching, Mentoring & Bimbingan (25) ---
		"coach", "coaching", "life coach", "career coach", "fitness coach",
		"mentor", "mentoring", "pembimbing", "bimbingan", "pembina",
		"pendamping", "konselor", "counselor", "konseling", "psikolog",
		"fasilitator", "facilitator", "trainer", "training", "pelatih",
		"instruktur", "instructor", "tutor", "tutoring", "motivator",

		// --- Guru, Pengajar & Pembicara (25) ---
		"guru", "pak guru", "bu guru", "guru les", "guru privat",
		"guru ngaji", "guru olahraga", "guru bk", "guru kelas", "teacher",
		"wali kelas", "walas", "kepala sekolah", "kepsek", "wakasek",
		"sir", "miss", "pengajar", "pendidik", "edukator",
		"educator", "speaker", "pembicara", "narasumber", "narsum",

		// --- Dosen, Kampus & Peran Akademik (25) ---
		"dosen", "dospem", "dosen pembimbing", "dosen wali", "doswal",
		"dosen penguji", "penguji", "reviewer", "assessor", "asesor",
		"profesor", "professor", "prof", "kaprodi", "kajur",
		"dekan", "wakil dekan", "rektor", "warek", "asdos",
		"asisten dosen", "aslab", "asisten lab", "pustakawan", "peneliti",

		// --- Lingkungan Sekolah & Perguruan Tinggi (25) ---
		"akademik", "kemahasiswaan", "kampus", "universitas", "institut",
		"politeknik", "akademi", "fakultas", "jurusan", "prodi",
		"perpustakaan", "perpus", "laboratorium", "lab", "sekolah",
		"mahasiswa", "mhs", "maba", "pelajar", "siswa",
		"siswi", "murid", "santri", "pesantren", "madrasah",

		// --- Belajar, Kuliah & Riset (25) ---
		"kuliah", "matkul", "perkuliahan", "belajar", "study",
		"study group", "study club", "kelompok belajar", "belajar bareng", "belajar bersama",
		"skripsi", "tesis", "disertasi", "tugas akhir", "sempro",
		"semhas", "sidang", "praktikum", "tugas", "karya ilmiah",
		"riset", "research", "penelitian", "jurnal", "publikasi",

		// --- Bootcamp, Workshop, Webinar & Literasi (25) ---
		"bootcamp", "workshop", "webinar", "seminar", "simposium",
		"lokakarya", "pelatihan", "diklat", "sertifikasi", "sertifikat",
		"kelas online", "class", "course", "edukasi", "education",
		"akademi online", "kuliah umum", "talkshow", "sharing session", "diskusi",
		"forum belajar", "literasi", "book club", "reading club", "bedah buku",

		// --- Lomba, Kompetisi & Prestasi (25) ---
		"lomba", "kompetisi", "competition", "turnamen", "tournament",
		"olimpiade", "olympiad", "hackathon", "ideathon", "datathon",
		"techleague", "gemastik", "ctf", "pkm", "pimnas",
		"debat", "debate", "pidato", "speech", "karya tulis",
		"business case", "juri", "judge", "finalis", "delegasi",

		// --- Organisasi, Kepanitiaan & Kerelawanan (25) ---
		"organisasi", "ormawa", "bem", "dpm", "senat",
		"hima", "hmj", "ukm", "osis", "mpk",
		"pramuka", "paskibra", "pmr", "rohis", "mapala",
		"panitia", "kepanitiaan", "pengurus", "kader", "komite",
		"volunteer", "relawan", "bakti sosial", "baksos", "pengabdian",

		// --- Tour Guide, Pemandu & Program Lapangan (25) ---
		"tour guide", "guide", "pemandu", "pemandu wisata", "local guide",
		"tour leader", "field guide", "mountain guide", "pemandu acara", "moderator",
		"edutrip", "field trip", "study tour", "kunjungan industri", "outbound",
		"beasiswa", "scholarship", "mentee", "fellowship", "residency",
		"kkn", "mbkm", "studi independen", "exchange", "student exchange",

		// --- Olahraga, Fitness & Kebiasaan Produktif (25) ---
		"personal trainer", "pelatih gym", "pelatih futsal", "pelatih renang", "pelatih bela diri",
		"gym", "fitness", "workout", "calisthenics", "pilates",
		"yoga", "meditasi", "mindfulness", "jurnal harian", "habit",
		"jadwal latihan", "latihan", "training camp", "dojo", "sensei",
		"sifu", "sparring", "marathon", "running club", "komunitas lari",

		// --- Pengembangan Diri, Kajian & Komunitas Skill (25) ---
		"pengembangan diri", "self improvement", "self growth", "produktivitas", "productivity",
		"kajian", "pengajian", "majelis", "ta'lim", "halaqah",
		"ustadz", "ustadzah", "ustad", "murobbi", "murobbiyah",
		"pendeta", "romo", "pastor", "bhante", "rohaniwan",
		"komunitas baca", "komunitas tulis", "komunitas bahasa", "language exchange", "english club",

		// --- Ujian, Komunitas Tech/Kreatif & Sosial (25) ---
		"ielts", "toefl", "utbk", "snbt", "snbp",
		"cpns", "pppk", "kedinasan", "try out", "tryout",
		"coding club", "tech community", "developer community", "study jam", "open source",
		"karang taruna", "katar", "remaja masjid", "irma", "kegiatan sosial",
		"networking", "mastermind", "inkubator", "akselerator", "komunitas kreatif",
	},

	// 110 item (rekan setara, divisi, departemen, fungsi kantor, peran teknis/tim, koordinasi)
	models_enums.RelationWorkPartner: {
		// --- 110 item lama ---
		"rekan", "rekan kerja", "colleague", "partner kerja", "coworker",
		"tim", "team", "divisi", "division", "departemen",
		"department", "dept", "kantor", "office", "unit",
		"bagian", "subdivisi", "bidang", "biro", "seksi",
		"proyek", "project", "projek", "squad", "crew",
		"kru", "staff", "staf", "karyawan", "pegawai",
		"employee", "intern", "magang", "pkl", "trainee",
		"probation", "koordinator", "coordinator", "koor", "pic",
		"admin kantor", "admin internal", "admin divisi", "admin proyek", "sekretaris",
		"secretary", "bendahara", "notulis", "hr", "hrd",
		"hrga", "ga", "general affair", "people ops", "recruiter",
		"talent acquisition", "finance", "keuangan", "accounting", "akuntansi",
		"akuntan", "tax", "pajak", "audit", "auditor",
		"payroll", "procurement", "purchasing", "legal", "compliance",
		"it", "tech", "developer", "dev", "programmer",
		"engineer", "backend", "frontend", "fullstack", "devops",
		"sysadmin", "network", "database", "dba", "qa",
		"tester", "data analyst", "ui/ux", "desain", "design",
		"designer", "graphic designer", "marketing", "digital marketing", "socmed",
		"content writer", "copywriter", "sales", "business dev", "bd",
		"account executive", "ae", "operasional", "operations", "ops",
		"koordinasi", "rapat", "meeting", "standup", "sprint",

		// --- Pindahan dari PRODUCTIVE (85 item) ---
		"bos", "boss", "big boss", "bigboss", "bos besar",
		"atasan", "pimpinan", "pemimpin", "majikan", "direktur",
		"dirut", "direktur utama", "direksi", "director", "managing director",
		"ceo", "cfo", "cto", "coo", "cmo",
		"cio", "cpo", "vp", "svp", "evp",
		"vice president", "president", "presdir", "komisaris", "founder",
		"co-founder", "cofounder", "owner", "pemilik", "manager",
		"manajer", "gm", "general manager", "asisten manager", "asmen",
		"assistant manager", "project manager", "product manager", "engineering manager", "ops manager",
		"hr manager", "finance manager", "sales manager", "marketing manager", "branch manager",
		"supervisor", "spv", "team lead", "tech lead", "squad lead",
		"lead", "leader", "group lead", "shift lead", "line lead",
		"head", "department head", "division head", "head of", "branch head",
		"pengawas", "kepala divisi", "kadiv", "kepala bagian", "kabag",
		"kepala bidang", "kabid", "kepala unit", "kasi", "kepala seksi",
		"kepala cabang", "kacab", "kepala toko", "kepala gudang", "mandor",
		"kasubag", "kasubdit", "kapus", "kanit", "penasehat",

		// --- C-Level Tambahan, Direksi & Board (25 item) ---
		"cso", "cro", "cdo", "ciso", "chro",
		"clo", "cbo", "caio", "cco", "c-level",
		"dirkeu", "dirkom", "dirops", "dirtek", "dirpem",
		"bod", "boc", "komut", "komisaris utama", "komisaris independen",
		"chairman", "chairwoman", "executive", "exec", "advisor",

		// --- Manajemen Menengah & Spesialis (25 item) ---
		"deputy", "deputi", "wakil direktur", "wadir", "associate director",
		"senior manager", "country manager", "regional manager", "area manager", "account manager",
		"office manager", "store manager", "shift manager", "it manager", "business manager",
		"superintendent", "foreman", "section head", "sub lead", "kapten tim",
		"principal", "specialist", "analyst", "officer", "senior staff",

		// --- Kementerian, Pemerintahan & BUMN (35 item) ---
		"menteri", "wamen", "wakil menteri", "menko", "sekjen",
		"irjen", "dirjen", "sesjen", "kementerian", "kemendag",
		"kemenkeu", "kemenkes", "kemnaker", "kemenperin", "kemenag",
		"kemenhub", "bumn", "bumd", "dinas", "instansi",
		"pemda", "pemprov", "pns", "asn", "honorer",
		"stafsus", "staf ahli", "eselon", "kabiro", "kadis",
		"sekdis", "sekda", "inspektorat", "sekretariat", "setjen",

		// --- Perusahaan, Struktur & Mitra Bisnis (25 item) ---
		"perusahaan", "korporasi", "corporate", "corp", "company",
		"enterprise", "startup", "agency", "agensi", "subsidiary",
		"konsultan", "consultant", "consulting", "firma", "kantor cabang",
		"hq", "headquarter", "kantor pusat", "cabang", "holding",
		"mitra", "partner bisnis", "business partner", "klien", "client",

		// --- Tech, Engineering, Product & Data (30 item) ---
		"software engineer", "swe", "mobile dev", "android dev", "ios dev",
		"web dev", "cloud engineer", "sre", "ml engineer", "ai engineer",
		"data engineer", "data scientist", "bi analyst", "system analyst", "business analyst",
		"product owner", "scrum master", "solution architect", "ui designer", "ux designer",
		"ux researcher", "product designer", "motion designer", "tech writer", "cybersecurity",
		"infosec", "secops", "it support", "noc", "qc",

		// --- Admin, Back-Office, Finance & HR (25 item) ---
		"administrasi", "admin ops", "admin hr", "tata usaha", "resepsionis",
		"receptionist", "front office", "back office", "clerk", "arsiparis",
		"office boy", "housekeeping", "pramubakti", "satpam", "treasury",
		"bookkeeper", "internal audit", "controller", "supply chain", "inventory",
		"warehouse", "hrbp", "industrial relations", "humas", "public relations",

		// --- Marketing, Sales, Growth & Strategy (20 item) ---
		"brand manager", "brand", "campaign", "seo", "sem",
		"performance marketing", "growth", "social media", "kol", "pr executive",
		"account director", "sales executive", "sales rep", "bdr", "sdr",
		"partnership", "bizdev", "strategy", "strategist", "pmo",

		// --- Status Kerja & Koordinasi (20 item) ---
		"kontrak", "outsourcing", "fulltime", "parttime", "shift",
		"wfo", "wfh", "hybrid", "lembur", "absensi",
		"cuti", "kpi", "okr", "briefing", "kickoff",
		"brainstorming", "sync", "townhall", "onboarding", "retrospective",
	},

	// 300 item (keluarga inti & besar lintas bahasa daerah/Inggris)
	models_enums.RelationFamily: {
		// --- 115 item lama ---
		"ayah", "ayahku", "papa", "papaku", "papah",
		"bapak", "bapakku", "bpk", "abi", "abah",
		"papi", "baba", "daddy", "dad", "paps",
		"ibu", "ibuku", "mama", "mamaku", "mamah",
		"mami", "bunda", "bundaku", "umi", "ummi",
		"umma", "mom", "mommy", "mamih", "emak",
		"mak", "nyokap", "bokap", "ortu", "orang tua",
		"kakak", "kakakku", "cici", "koko", "teteh",
		"engkoh", "uda", "uni", "abangku", "family",
		"adik", "adikku", "adek", "adekku", "adeku",
		"dik", "bungsu", "sulung", "saudara", "saudaraku",
		"kakek", "kakekku", "nenek", "nenekku", "eyang",
		"eyang kakung", "eyang putri", "mbah", "mbah kakung", "mbah putri",
		"aki", "nini", "opa", "oma", "kung",
		"uti", "engkong", "nyai", "datuk", "opung",
		"om", "omku", "tante", "tanteku", "paman",
		"bibi", "pakde", "bude", "pakdhe", "budhe",
		"paklek", "bulek", "paklik", "bulik", "uwa",
		"wak", "tulang", "bou", "amang", "inang",
		"sepupu", "keponakan", "ponakan", "cucu", "cicit",
		"mertua", "mertuaku", "ayah mertua", "ibu mertua", "ipar",
		"besan", "keluarga", "keluarga besar", "famili", "grup rumah",
		"big family", "my family", "grup keluarga", "keluarga inti", "saudara kandung",

		// --- Variasi Ayah, Ibu, Islami & Slang ID (30 item) ---
		"ayahanda", "ibunda", "abuya", "abati", "umiku",
		"abiku", "abahku", "papiku", "mamiku", "mams",
		"papap", "mamap", "emakku", "makku", "bokapku",
		"nyokapku", "ortuku", "boknyok", "nyokap bokap", "bokap nyokap",
		"mama papa", "papa mama", "ayah bunda", "abi umi", "bapak ibu",
		"bapak tiri", "ayah tiri", "ibu tiri", "mama tiri", "papa tiri",

		// --- Anak, Ipar, Slang & Grup Keluarga (30 item) ---
		"anakku", "anak sulung", "anak tengah", "anak bungsu", "bontot",
		"putraku", "putriku", "mantu", "menantu", "adik ipar",
		"kakak ipar", "adik kandung", "kakak kandung", "adik tiri", "kakak tiri",
		"saudara tiri", "dedek", "dedekku", "bocilku", "si bungsu",
		"keluargaku", "grup ortu", "trah", "bani", "silsilah",
		"famgath", "family gathering", "kumpul keluarga", "arisan keluarga", "reuni keluarga",

		// --- Bahasa Jawa (30 item) ---
		"simbah", "simbah kakung", "simbah putri", "mbahku", "eyangku",
		"mbah uti", "mbah kung", "mbah buyut", "buyut", "canggah",
		"pakdeku", "budeku", "paklekku", "bulekku", "pakdheku",
		"budheku", "paklikku", "bulikku", "mamake", "bapake",
		"pakne", "mbokne", "biyung", "simbok", "kangmas",
		"mbakyu", "mbakyuku", "mbahe", "eyange", "sedulur",

		// --- Bahasa Sunda (10 item) ---
		"tetehku", "akang", "akangku", "mamang", "incu",
		"bapa", "pun bapa", "pun biang", "uwaku", "uyut",

		// --- Betawi (10 item) ---
		"babeh", "babehku", "nyak", "encang", "encing",
		"ncang", "ncing", "mpok", "mpokku", "engkongku",

		// --- Minang & Melayu (10 item) ---
		"amak", "etek", "mamak", "udaku", "uniku",
		"angah", "mak ngah", "pak ngah", "pak tuo", "mak tuo",

		// --- Batak (15 item) ---
		"ompung", "ompung doli", "ompung boru", "opung doli", "opung boru",
		"namboru", "amangboru", "nantulang", "amangtua", "inangtua",
		"amanguda", "inanguda", "lae", "ito", "pariban",

		// --- Tionghoa-Indonesia (10 item) ---
		"cici", "koko", "engko", "cece", "meimei",
		"gege", "jiejie", "akong", "kongkong", "popo",

		// --- Bali & Indonesia Timur (10 item) ---
		"pekak", "dadong", "tete", "nene", "tanta",
		"mama tua", "bapa tua", "mama kecil", "bapa kecil", "bapa ade",

		// --- Bahasa Inggris & English Slang (50 item) ---
		"father", "mother", "parents", "my parents", "my dad",
		"my mom", "pops", "dada", "mum", "mummy",
		"momma", "brother", "my brother", "big bro", "lil bro",
		"sister", "my sister", "big sis", "lil sis", "sibling",
		"siblings", "grandpa", "granddad", "grandfather", "gramps",
		"grandma", "granny", "grandmother", "nana", "grandson",
		"granddaughter", "uncle", "aunt", "auntie", "aunty",
		"cousin", "nephew", "niece", "in-law", "in-laws",
		"father-in-law", "mother-in-law", "brother-in-law", "sister-in-law", "stepdad",
		"stepmom", "fam", "fams", "ohana", "family group",
	},

	// 120 item (pertemanan, sapaan sopan, alumni, kampus/organisasi, lingkungan/RT-RW, hobi, gaming)
	models_enums.RelationFriend: {
		// --- 120 item lama ---
		"teman", "temen", "kawan", "sahabat", "sobat",
		"sob", "bestie", "besti", "bro", "brok",
		"bray", "bre", "sis", "sist", "cuy",
		"coy", "gan", "kuy", "lur", "dulur",
		"rek", "gaes", "guys", "geng", "gang",
		"gengs", "circle", "tongkrongan", "nongkrong", "mabar",
		"komunitas", "community", "perkumpulan", "paguyuban", "forum",
		"klub", "club", "fans", "fanbase", "fandom",
		"hobi", "hobby", "alumni", "alumnus", "angkatan",
		"reuni", "kelas", "sekelas", "angkatan sma", "alumni smp",
		"alumni sma", "alumni smk", "alumni sd", "kampus", "kuliah",
		"maba", "mahasiswa", "mhs", "bem", "hima",
		"hmj", "ukm", "osis", "mpk", "pramuka",
		"paskibra", "rohis", "pmr", "panitia", "17an",
		"karang taruna", "katar", "remaja masjid", "irma", "pengajian",
		"arisan", "tetangga", "warga", "rt", "rw",
		"pak rt", "bu rt", "pak rw", "bu rw", "komplek",
		"perumahan", "blok", "asrama", "anak kos", "cluster",
		"gowes", "sepeda", "futsal", "badminton", "bultang",
		"basket", "voli", "bola", "sepak bola", "lari",
		"running", "hiking", "mendaki", "mancing", "touring",
		"game", "gaming", "gamer", "guild", "clan",
		"roblox", "mlbb", "pubg", "valorant", "genshin",
		"mas", "mbak", "bang", "kak", "neng",

		// --- Game Mobile Populer: MOBA, Battle Royale, Shooter & Sports (40 item) ---
		"mobile legends", "mobile legend", "ml", "mole", "free fire",
		"ff", "epep", "free fire max", "ff max", "pubgm",
		"pubg mobile", "codm", "call of duty", "hok", "honor of kings",
		"aov", "arena of valor", "wild rift", "lolwr", "vainglory",
		"blood strike", "farlight", "delta force", "arena breakout", "standoff 2",
		"brawl stars", "clash royale", "coc", "clash of clans", "boom beach",
		"efootball", "pes", "fifa", "fc mobile", "ea fc",
		"dream league", "dls", "8 ball pool", "carrom", "point blank",

		// --- Game Gacha, Anime & RPG (25 item) ---
		"genshin impact", "honkai", "hsr", "honkai star rail", "honkai impact",
		"hi3", "zzz", "zenless", "wuwa", "wuthering waves",
		"nikke", "blue archive", "arknights", "fgo", "fate grand order",
		"pgr", "epic seven", "summoners war", "uma musume", "cookie run",
		"guardian tales", "toram", "ragnarok", "rox", "dragon nest",

		// --- Game PC, Console, Sandbox & Co-op (35 item) ---
		"minecraft", "mcpe", "mc", "terraria", "stardew valley",
		"gta", "gta v", "gta 5", "fivem", "gta rp",
		"dota", "dota 2", "lol", "league of legends", "cs2",
		"csgo", "counter strike", "apex legends", "fortnite", "overwatch",
		"rainbow six", "r6", "warzone", "tarkov", "left 4 dead",
		"l4d2", "phasmophobia", "lethal company", "dead by daylight", "content warning",
		"palworld", "elden ring", "skyrim", "witcher", "monster hunter",

		// --- Game Santai, Lokal, Party, Mode Roblox & Board/Card (25 item) ---
		"among us", "stumble guys", "fall guys", "block blast", "hay day",
		"bussid", "bus simulator", "sakura school", "zepeto", "growtopia",
		"lost saga", "ayodance", "blox fruits", "brookhaven", "obby",
		"uno", "ludo", "monopoli", "catur", "chess",
		"werewolf", "board game", "remi", "domino", "gaple",

		// --- Platform, Genre, Esport & Slang Gaming (35 item) ---
		"steam", "discord", "dc", "twitch", "playstation",
		"ps4", "ps5", "xbox", "nintendo", "switch",
		"warnet", "valo", "pb", "push rank", "ranked",
		"scrim", "party", "custom room", "by1", "winstreak",
		"moba", "fps", "rpg", "mmorpg", "battle royale",
		"esport", "esports", "pro player", "streamer", "gacha",
		"main game", "gg", "afk", "noob", "carry",

		// --- Pop-Culture, Hiburan & Slang Pertemanan WA (20 item) ---
		"anime", "wibu", "manga", "manhwa", "webtoon",
		"kpop", "hallyu", "drakor", "dracin", "nonton bareng",
		"nobar", "karaoke", "konser", "cosplay", "komik",
		"ngopi", "gabut", "ngobrol", "meme", "wkwk",
	},
}

type contactPhrase struct {
	raw    string // contoh: " ibu kos ", " dr. ", " j&t "
	clean  string // contoh: " ibu kos ", " dr ", " j t "
	weight int    // jumlah kata frasa asli
}

type contactSymbol struct {
	category string
	token    string
}

var relationCategories = []string{
	models_enums.RelationTransactional,
	models_enums.RelationPartner,
	models_enums.RelationProductive,
	models_enums.RelationWorkPartner,
	models_enums.RelationFamily,
	models_enums.RelationFriend,
}

var (
	compiledContactPhrases map[string][]contactPhrase
	compiledContactSymbols []contactSymbol
)

func contactHasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func buildContactHaystacks(text string) (rawLower, rawPadded, cleanPadded string) {
	// Buang karakter format tak terlihat (ZWSP, LRM, RLM, BOM),
	// tapi pertahankan ZWJ (U+200D) agar emoji gabungan seperti ❤️‍🔥 tetap utuh.
	var lb strings.Builder
	lb.Grow(len(text))
	for _, r := range strings.ToLower(text) {
		if unicode.Is(unicode.Cf, r) && r != '\u200d' {
			lb.WriteByte(' ')
			continue
		}
		lb.WriteRune(r)
	}
	rawLower = lb.String()

	// Pisah spasi & pembungkus umum; pertahankan . - & / ' untuk "dr.", "j&t", "ui/ux", "co-founder".
	rawWords := strings.FieldsFunc(rawLower, func(r rune) bool {
		if unicode.IsSpace(r) {
			return true
		}
		switch r {
		case '(', ')', '[', ']', '{', '}', ',', ';', ':', '"', '|', '!', '?', '~':
			return true
		}
		return false
	})
	rawPadded = " " + strings.Join(rawWords, " ") + " "

	// Versi bersih (huruf & angka saja) agar "Budi_Kantor", "Dr.Andi", "Sayang❤️", "Pre Order" ikut kena.
	cleanWords := strings.FieldsFunc(rawLower, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	cleanPadded = " " + strings.Join(cleanWords, " ") + " "

	return rawLower, rawPadded, cleanPadded
}

func init() {
	compiledContactPhrases = make(map[string][]contactPhrase, len(relationCategories))
	seenSym := make(map[string]struct{})

	for _, category := range relationCategories {
		kws := RelationKeywords[category]
		seenPhrase := make(map[string]struct{}, len(kws))
		list := make([]contactPhrase, 0, len(kws))

		for _, kw := range kws {
			trimmed := strings.ToLower(strings.TrimSpace(kw))
			if trimmed == "" {
				continue
			}

			// Keyword murni non-huruf (emoji romantis, "<3", "<33", "♡", "❥")
			if !contactHasLetter(trimmed) {
				symKey := category + "\x00" + trimmed
				if _, dup := seenSym[symKey]; dup {
					continue
				}
				seenSym[symKey] = struct{}{}
				compiledContactSymbols = append(compiledContactSymbols, contactSymbol{
					category: category,
					token:    trimmed,
				})
				continue
			}

			rawWords := strings.Fields(trimmed)
			if len(rawWords) == 0 {
				continue
			}
			rawKey := " " + strings.Join(rawWords, " ") + " "
			if _, dup := seenPhrase[rawKey]; dup {
				continue
			}
			seenPhrase[rawKey] = struct{}{}

			cleanWords := strings.FieldsFunc(trimmed, func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsDigit(r)
			})
			cleanKey := ""
			if len(cleanWords) > 0 {
				cleanKey = " " + strings.Join(cleanWords, " ") + " "
			}

			list = append(list, contactPhrase{
				raw:    rawKey,
				clean:  cleanKey,
				weight: len(rawWords),
			})
		}

		compiledContactPhrases[category] = list
	}

	// Urutkan simbol terpanjang dulu agar "❤️‍🔥" tidak ikut dihitung sebagai "❤️" dan "❤"
	sort.Slice(compiledContactSymbols, func(i, j int) bool {
		return len(compiledContactSymbols[i].token) > len(compiledContactSymbols[j].token)
	})
}

func ContactClassificationOutput(p *string) string {
	// Input nil / kosong / spasi / cuma karakter tak terlihat -> UNKNOWN
	if p == nil || strings.TrimSpace(*p) == "" {
		return models_enums.RelationUnknown
	}

	rawLower, rawPadded, cleanPadded := buildContactHaystacks(*p)
	if strings.TrimSpace(rawLower) == "" {
		return models_enums.RelationUnknown
	}

	scores := make(map[string]int, len(relationCategories))

	// 1. Cocokkan frasa & kata (deduplicated + bobot panjang frasa)
	for _, category := range relationCategories {
		for _, ph := range compiledContactPhrases[category] {
			if strings.Contains(rawPadded, ph.raw) || (ph.clean != "" && strings.Contains(cleanPadded, ph.clean)) {
				scores[category] += ph.weight
			}
		}
	}

	// 2. Cocokkan simbol/emoji romantis (konsumsi terpanjang dulu, aman tanpa spasi)
	symText := rawLower
	for _, sym := range compiledContactSymbols {
		if strings.Contains(symText, sym.token) {
			scores[sym.category]++
			symText = strings.ReplaceAll(symText, sym.token, " ")
		}
	}

	// 3. Skor kosong (0), sama, atau ambigu -> FRIEND
	bestCategory := models_enums.RelationFriend
	bestScore := 0
	tied := false

	for _, category := range relationCategories {
		s := scores[category]
		if s == 0 {
			continue
		}
		if s > bestScore {
			bestScore = s
			bestCategory = category
			tied = false
		} else if s == bestScore {
			tied = true
		}
	}

	if bestScore == 0 || tied {
		return models_enums.RelationFriend
	}

	return bestCategory
}
