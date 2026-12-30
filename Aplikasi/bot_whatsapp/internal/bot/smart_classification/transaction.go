package smart_classification

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

// Kalo benar artinya kata yang menunjuk diri sendiri, kalo salah artinya kata yang menunjuk orang lain

var KeywordPenunjuk map[bool][]string = map[bool][]string{
	true: {
		// 1. Kata ganti dasar & variasi gaul/informal
		"gw", "gue", "gua", "aku", "saya", "ane", "w", "kulo", "awak", "beta",
		"gw aja", "gue aja", "gua aja", "aku aja", "saya aja", "ane aja", "w aja",
		"gw doang", "gue doang", "gua doang", "aku doang", "saya doang", "ane doang", "w doang",
		"gw cuma", "gue cuma", "gua cuma", "aku cuma", "saya cuma", "ane cuma",
		"gw cuman", "gue cuman", "gua cuman", "aku cuman", "saya cuman", "ane cuman",
		"gw hanya", "gue hanya", "gua hanya", "aku hanya", "saya hanya", "ane hanya",
		"gw sendiri", "gue sendiri", "gua sendiri", "aku sendiri", "saya sendiri", "ane sendiri", "sendiri", "diri sendiri",
		"gw sorangan", "gue sorangan", "gua sorangan", "aku sorangan", "saya sorangan",

		// 2. Preposisi & arah (dengan dan tanpa spasi)
		"dari gw", "dari gue", "dari gua", "dari aku", "dari saya", "dari ane", "dari w",
		"darigw", "darigue", "darigua", "dariaku", "darisaya", "dariane", "dariw",
		"buat gw", "buat gue", "buat gua", "buat aku", "buat saya", "buat ane", "buat w",
		"buatgw", "buatgue", "buatgua", "buataku", "buatsaya", "buatane", "buatw",
		"untuk gw", "untuk gue", "untuk gua", "untuk aku", "untuk saya", "untuk ane", "untuk w",
		"untukgw", "untukgue", "untukgua", "untukaku", "untuksaya", "untukane", "untukw",
		"ke gw", "ke gue", "ke gua", "ke aku", "ke saya", "ke ane", "ke w",
		"kegw", "kegue", "kegua", "keaku", "kesaya", "keane", "kew",
		"sama gw", "sama gue", "sama gua", "sama aku", "sama saya", "sama ane", "sama w",
		"samagw", "samague", "samagua", "samaaku", "samasaya", "samaane", "samaw",
		"bareng gw", "bareng gue", "bareng gua", "bareng aku", "bareng saya", "bareng ane",
		"sama2 gw", "sama2 gue", "sama2 gua", "sama2 aku", "sama2 saya",
		"buat gw sendiri", "buat gue sendiri", "buat gua sendiri", "buat aku sendiri", "buat saya sendiri",
		"untuk gw sendiri", "untuk gue sendiri", "untuk gua sendiri", "untuk aku sendiri", "untuk saya sendiri",
		"dari gw sendiri", "dari gue sendiri", "dari gua sendiri", "dari aku sendiri", "dari saya sendiri",

		// 3. Kepemilikan & akhiran (-nya)
		"milik gw", "milik gue", "milik gua", "milik aku", "milik saya", "milik ane",
		"punya gw", "punya gue", "punya gua", "punya aku", "punya saya", "punya ane",
		"gw punya", "gue punya", "gua punya", "aku punya", "saya punya", "ane punya",
		"gwnya", "guenya", "guanya", "akunya", "sayanya", "anenya",
		"gw punya nih", "gue punya nih", "gua punya nih", "aku punya nih", "saya punya nih",
		"punya gw nih", "punya gue nih", "punya gua nih", "punya aku nih", "punya saya nih",
		"milik gw sendiri", "milik gue sendiri", "milik gua sendiri", "milik aku sendiri", "milik saya sendiri",
		"punya gw sendiri", "punya gue sendiri", "punya gua sendiri", "punya aku sendiri", "punya saya sendiri",

		// 4. Partikel & ekspresi santai / penegasan
		"gw nih", "gue nih", "gua nih", "aku nih", "saya nih", "ane nih", "w nih",
		"gw dong", "gue dong", "gua dong", "aku dong", "saya dong", "ane dong", "w dong",
		"gw sih", "gue sih", "gua sih", "aku sih", "saya sih", "ane sih", "w sih",
		"gw kok", "gue kok", "gua kok", "aku kok", "saya kok", "ane kok", "w kok",
		"gw ya", "gue ya", "gua ya", "aku ya", "saya ya", "ane ya", "w ya",
		"gw deh", "gue deh", "gua deh", "aku deh", "saya deh", "ane deh", "w deh",
		"gw lah", "gue lah", "gua lah", "aku lah", "saya lah", "ane lah", "w lah",
		"gw kan", "gue kan", "gua kan", "aku kan", "saya kan", "ane kan", "w kan",
		"gw mah", "gue mah", "gua mah", "aku mah", "saya mah", "ane mah", "w mah",
		"gw kek", "gue kek", "gua kek", "aku kek", "saya kek", "ane kek",
		"gw tuh", "gue tuh", "gua tuh", "aku tuh", "saya tuh", "ane tuh", "w tuh",
		"gw tu", "gue tu", "gua tu", "aku tu", "saya tu", "ane tu",

		// 5. Urutan, waktu, giliran & prioritas
		"gw dulu", "gue dulu", "gua dulu", "aku dulu", "saya dulu", "ane dulu", "w dulu",
		"duluan gw", "duluan gue", "duluan gua", "duluan aku", "duluan saya",
		"gw duluan", "gue duluan", "gua duluan", "aku duluan", "saya duluan",
		"giliran gw", "giliran gue", "giliran gua", "giliran aku", "giliran saya", "giliran ane",
		"gilirannya gw", "gilirannya gue", "gilirannya gua", "gilirannya aku", "gilirannya saya",
		"bagian gw", "bagian gue", "bagian gua", "bagian aku", "bagian saya", "bagian ane",
		"jatah gw", "jatah gue", "jatah gua", "jatah aku", "jatah saya", "jatah ane",
		"porsi gw", "porsi gue", "porsi gua", "porsi aku", "porsi saya", "porsi ane",
		"kuota gw", "kuota gue", "kuota gua", "kuota aku", "kuota saya",

		// 6. Tanggung jawab, sudut pandang & konteks spesifik
		"urusan gw", "urusan gue", "urusan gua", "urusan aku", "urusan saya", "urusan ane",
		"tanggung jawab gw", "tanggung jawab gue", "tanggung jawab gua", "tanggung jawab aku", "tanggung jawab saya",
		"tugas gw", "tugas gue", "tugas gua", "tugas aku", "tugas saya", "tugas ane",
		"kerjaan gw", "kerjaan gue", "kerjaan gua", "kerjaan aku", "kerjaan saya",
		"masalah gw", "masalah gue", "masalah gua", "masalah aku", "masalah saya",
		"pendapat gw", "pendapat gue", "pendapat gua", "pendapat aku", "pendapat saya",
		"menurut gw", "menurut gue", "menurut gua", "menurut aku", "menurut saya",
		"versi gw", "versi gue", "versi gua", "versi aku", "versi saya",
		"ide gw", "ide gue", "ide gua", "ide aku", "ide saya",
		"rencana gw", "rencana gue", "rencana gua", "rencana aku", "rencana saya",
		"pilihan gw", "pilihan gue", "pilihan gua", "pilihan aku", "pilihan saya",
		"keputusan gw", "keputusan gue", "keputusan gua", "keputusan aku", "keputusan saya",
		"posisi gw", "posisi gue", "posisi gua", "posisi aku", "posisi saya",
		"kondisi gw", "kondisi gue", "kondisi gua", "kondisi aku", "kondisi saya",
		"keadaan gw", "keadaan gue", "keadaan gua", "keadaan aku", "keadaan saya",
		"jadwal gw", "jadwal gue", "jadwal gua", "jadwal aku", "jadwal saya",
		"waktu gw", "waktu gue", "waktu gua", "waktu aku", "waktu saya",
		"uang gw", "uang gue", "uang gua", "uang aku", "uang saya",
		"duit gw", "duit gue", "duit gua", "duit aku", "duit saya",
		"barang gw", "barang gue", "barang gua", "barang aku", "barang saya",
		"akun gw", "akun gue", "akun gua", "akun aku", "akun saya",
		"hp gw", "hp gue", "hp gua", "hp aku", "hp saya",
		"rumah gw", "rumah gue", "rumah gua", "rumah aku", "rumah saya",
		"tempat gw", "tempat gue", "tempat gua", "tempat aku", "tempat saya",

		// 7. Penunjukan tidak langsung / refleksif / frasa lanjutan
		"buat gw aja", "buat gue aja", "buat gua aja", "buat aku aja", "buat saya aja",
		"untuk gw aja", "untuk gue aja", "untuk gua aja", "untuk aku aja", "untuk saya aja",
		"dari gw aja", "dari gue aja", "dari gua aja", "dari aku aja", "dari saya aja",
		"ke gw aja", "ke gue aja", "ke gua aja", "ke aku aja", "ke saya aja",
		"sama gw aja", "sama gue aja", "sama gua aja", "sama aku aja", "sama saya aja",
		"biar gw", "biar gue", "biar gua", "biar aku", "biar saya",
		"biar gw aja", "biar gue aja", "biar gua aja", "biar aku aja", "biar saya aja",
		"biar gw yang", "biar gue yang", "biar gua yang", "biar aku yang", "biar saya yang",
		"gw yang", "gue yang", "gua yang", "aku yang", "saya yang",
		"gw bakal", "gue bakal", "gua bakal", "aku bakal", "saya bakal",
		"gw mau", "gue mau", "gua mau", "aku mau", "saya mau",
		"gw pengen", "gue pengen", "gua pengen", "aku pengen", "saya pengen",
		"gw pingin", "gue pingin", "gua pingin", "aku pingin", "saya pingin",
		"gw udah", "gue udah", "gua udah", "aku udah", "saya udah",
		"gw sudah", "gue sudah", "gua sudah", "aku sudah", "saya sudah",
		"gw belum", "gue belum", "gua belum", "aku belum", "saya belum",
		"gw lagi", "gue lagi", "gua lagi", "aku lagi", "saya lagi",
		"gw juga", "gue juga", "gua juga", "aku juga", "saya juga",
		"gw pun", "gue pun", "gua pun", "aku pun", "saya pun",
		"gw turut", "gue turut", "gua turut", "aku turut", "saya turut",
		"gw ikut", "gue ikut", "gua ikut", "aku ikut", "saya ikut",
		"gw bantu", "gue bantu", "gua bantu", "aku bantu", "saya bantu",
	},
	false: {
		// 1. Kata ganti dasar & variasi gaul/formal
		"lu", "lo", "elu", "kamu", "anda", "dia", "doi", "beliau", "mereka", "engkau",
		"lu aja", "lo aja", "elu aja", "kamu aja", "anda aja", "dia aja", "doi aja", "mereka aja",
		"lu doang", "lo doang", "elu doang", "kamu doang", "anda doang", "dia doang", "doi doang", "mereka doang",
		"lu cuma", "lo cuma", "elu cuma", "kamu cuma", "dia cuma", "mereka cuma",
		"lu cuman", "lo cuman", "elu cuman", "kamu cuman", "dia cuman", "mereka cuman",
		"lu hanya", "lo hanya", "elu hanya", "kamu hanya", "anda hanya", "dia hanya", "mereka hanya",
		"lu sendiri", "lo sendiri", "elu sendiri", "kamu sendiri", "anda sendiri", "dia sendiri", "doi sendiri", "mereka sendiri",

		// 2. Preposisi & arah (dengan dan tanpa spasi)
		"dari lu", "dari lo", "dari elu", "dari kamu", "dari anda", "dari dia", "dari doi", "dari beliau", "dari mereka",
		"darilu", "darilo", "darielu", "darikamu", "darianda", "daridia", "daridoi", "darimereka",
		"buat lu", "buat lo", "buat elu", "buat kamu", "buat anda", "buat dia", "buat doi", "buat beliau", "buat mereka",
		"buatlu", "buatlo", "buatelu", "buatkamu", "buatanda", "buatdia", "buatdoi", "buatmereka",
		"untuk lu", "untuk lo", "untuk elu", "untuk kamu", "untuk anda", "untuk dia", "untuk doi", "untuk beliau", "untuk mereka",
		"untuklu", "untuklo", "untukelu", "untukkamu", "untukanda", "untukdia", "untukdoi", "untukmereka",
		"ke lu", "ke lo", "ke elu", "ke kamu", "ke anda", "ke dia", "ke doi", "ke beliau", "ke mereka",
		"kelu", "kelo", "keelu", "kekamu", "keanda", "kedia", "kedoi", "kemereka",
		"sama lu", "sama lo", "sama elu", "sama kamu", "sama anda", "sama dia", "sama doi", "sama beliau", "sama mereka",
		"samalu", "samalo", "samaelu", "samakamu", "samaanda", "samadia", "samadoi", "samamereka",
		"bareng lu", "bareng lo", "bareng elu", "bareng kamu", "bareng dia", "bareng doi", "bareng mereka",
		"buat lu sendiri", "buat lo sendiri", "buat elu sendiri", "buat kamu sendiri", "buat dia sendiri", "buat mereka sendiri",
		"untuk lu sendiri", "untuk lo sendiri", "untuk elu sendiri", "untuk kamu sendiri", "untuk dia sendiri", "untuk mereka sendiri",
		"dari lu sendiri", "dari lo sendiri", "dari elu sendiri", "dari kamu sendiri", "dari dia sendiri", "dari mereka sendiri",

		// 3. Kepemilikan & akhiran (-nya)
		"milik lu", "milik lo", "milik elu", "milik kamu", "milik anda", "milik dia", "milik doi", "milik beliau", "milik mereka",
		"punya lu", "punya lo", "punya elu", "punya kamu", "punya anda", "punya dia", "punya doi", "punya beliau", "punya mereka",
		"lu punya", "lo punya", "elu punya", "kamu punya", "anda punya", "dia punya", "doi punya", "mereka punya",
		"lunya", "lonya", "elunya", "kamunya", "andanya", "dianya", "doinya", "beliaunya", "merekanya",
		"lu punya nih", "lo punya nih", "elu punya nih", "kamu punya nih", "dia punya nih", "mereka punya nih",
		"punya lu nih", "punya lo nih", "punya elu nih", "punya kamu nih", "punya dia nih", "punya mereka nih",
		"milik lu sendiri", "milik lo sendiri", "milik kamu sendiri", "milik dia sendiri", "milik mereka sendiri",
		"punya lu sendiri", "punya lo sendiri", "punya kamu sendiri", "punya dia sendiri", "punya mereka sendiri",

		// 4. Partikel & ekspresi santai / penegasan
		"lu nih", "lo nih", "elu nih", "kamu nih", "anda nih", "dia nih", "doi nih", "mereka nih",
		"lu dong", "lo dong", "elu dong", "kamu dong", "anda dong", "dia dong", "doi dong", "mereka dong",
		"lu sih", "lo sih", "elu sih", "kamu sih", "anda sih", "dia sih", "doi sih", "mereka sih",
		"lu kok", "lo kok", "elu kok", "kamu kok", "anda kok", "dia kok", "doi kok", "mereka kok",
		"lu ya", "lo ya", "elu ya", "kamu ya", "anda ya", "dia ya", "doi ya", "mereka ya",
		"lu deh", "lo deh", "elu deh", "kamu deh", "anda deh", "dia deh", "doi deh", "mereka deh",
		"lu lah", "lo lah", "elu lah", "kamu lah", "anda lah", "dia lah", "doi lah", "mereka lah",
		"lu kan", "lo kan", "elu kan", "kamu kan", "anda kan", "dia kan", "doi kan", "mereka kan",
		"lu mah", "lo mah", "elu mah", "kamu mah", "anda mah", "dia mah", "doi mah", "mereka mah",
		"lu kek", "lo kek", "elu kek", "kamu kek", "dia kek", "doi kek", "mereka kek",
		"lu tuh", "lo tuh", "elu tuh", "kamu tuh", "anda tuh", "dia tuh", "doi tuh", "mereka tuh",
		"lu tu", "lo tu", "elu tu", "kamu tu", "dia tu", "doi tu", "mereka tu",

		// 5. Urutan, waktu, giliran & prioritas
		"lu dulu", "lo dulu", "elu dulu", "kamu dulu", "anda dulu", "dia dulu", "doi dulu", "mereka dulu",
		"duluan lu", "duluan lo", "duluan elu", "duluan kamu", "duluan dia", "duluan mereka",
		"lu duluan", "lo duluan", "elu duluan", "kamu duluan", "dia duluan", "mereka duluan",
		"giliran lu", "giliran lo", "giliran elu", "giliran kamu", "giliran anda", "giliran dia", "giliran mereka",
		"gilirannya lu", "gilirannya lo", "gilirannya kamu", "gilirannya dia", "gilirannya mereka",
		"bagian lu", "bagian lo", "bagian elu", "bagian kamu", "bagian anda", "bagian dia", "bagian mereka",
		"jatah lu", "jatah lo", "jatah elu", "jatah kamu", "jatah anda", "jatah dia", "jatah mereka",
		"porsi lu", "porsi lo", "porsi elu", "porsi kamu", "porsi anda", "porsi dia", "porsi mereka",
		"kuota lu", "kuota lo", "kuota kamu", "kuota dia", "kuota mereka",

		// 6. Tanggung jawab, sudut pandang & konteks spesifik
		"urusan lu", "urusan lo", "urusan elu", "urusan kamu", "urusan anda", "urusan dia", "urusan mereka",
		"tanggung jawab lu", "tanggung jawab lo", "tanggung jawab kamu", "tanggung jawab anda", "tanggung jawab dia", "tanggung jawab mereka",
		"tugas lu", "tugas lo", "tugas elu", "tugas kamu", "tugas anda", "tugas dia", "tugas mereka",
		"kerjaan lu", "kerjaan lo", "kerjaan elu", "kerjaan kamu", "kerjaan anda", "kerjaan dia", "kerjaan mereka",
		"masalah lu", "masalah lo", "masalah elu", "masalah kamu", "masalah anda", "masalah dia", "masalah mereka",
		"pendapat lu", "pendapat lo", "pendapat kamu", "pendapat anda", "pendapat dia", "pendapat mereka",
		"menurut lu", "menurut lo", "menurut elu", "menurut kamu", "menurut anda", "menurut dia", "menurut mereka",
		"versi lu", "versi lo", "versi elu", "versi kamu", "versi anda", "versi dia", "versi mereka",
		"ide lu", "ide lo", "ide kamu", "ide dia", "ide mereka",
		"rencana lu", "rencana lo", "rencana kamu", "rencana dia", "rencana mereka",
		"pilihan lu", "pilihan lo", "pilihan kamu", "pilihan dia", "pilihan mereka",
		"keputusan lu", "keputusan lo", "keputusan kamu", "keputusan dia", "keputusan mereka",
		"posisi lu", "posisi lo", "posisi kamu", "posisi dia", "posisi mereka",
		"jadwal lu", "jadwal lo", "jadwal kamu", "jadwal dia", "jadwal mereka",
		"waktu lu", "waktu lo", "waktu kamu", "waktu dia", "waktu mereka",
		"uang lu", "uang lo", "uang kamu", "uang dia", "uang mereka",
		"duit lu", "duit lo", "duit kamu", "duit dia", "duit mereka",
		"barang lu", "barang lo", "barang kamu", "barang dia", "barang mereka",
		"akun lu", "akun lo", "akun kamu", "akun dia", "akun mereka",
		"hp lu", "hp lo", "hp kamu", "hp dia", "hp mereka",
		"rumah lu", "rumah lo", "rumah kamu", "rumah dia", "rumah mereka",
		"tempat lu", "tempat lo", "tempat kamu", "tempat dia", "tempat mereka",

		// 7. Penunjukan tidak langsung, pihak ketiga, relasi & frasa lanjutan
		"orang lain", "pihak lain", "orang itu", "orang tersebut", "orang ini", "orang tadi", "orang sana", "orang situ",
		"si dia", "si doi", "anak itu", "anak tersebut", "orang yang", "pihak yang", "teman lu", "teman lo", "temen lu", "temen lo",
		"kawan lu", "kawan lo", "pacar lu", "pacar lo", "bos lu", "bos lo", "klien", "user", "pelanggan", "pembeli", "penjual",
		"buat lu aja", "buat lo aja", "buat kamu aja", "buat dia aja", "buat mereka aja",
		"untuk lu aja", "untuk lo aja", "untuk kamu aja", "untuk dia aja", "untuk mereka aja",
		"dari lu aja", "dari lo aja", "dari kamu aja", "dari dia aja", "dari mereka aja",
		"ke lu aja", "ke lo aja", "ke kamu aja", "ke dia aja", "ke mereka aja",
		"sama lu aja", "sama lo aja", "sama kamu aja", "sama dia aja", "sama mereka aja",
		"biar lu", "biar lo", "biar kamu", "biar dia", "biar mereka",
		"biar lu aja", "biar lo aja", "biar kamu aja", "biar dia aja", "biar mereka aja",
		"lu yang", "lo yang", "elu yang", "kamu yang", "anda yang", "dia yang", "doi yang", "mereka yang",
		"lu bakal", "lo bakal", "kamu bakal", "dia bakal", "mereka bakal",
		"lu mau", "lo mau", "elu mau", "kamu mau", "anda mau", "dia mau", "mereka mau",
		"lu pengen", "lo pengen", "kamu pengen", "dia pengen", "mereka pengen",
		"lu udah", "lo udah", "elu udah", "kamu udah", "anda udah", "dia udah", "mereka udah",
		"lu sudah", "lo sudah", "kamu sudah", "anda sudah", "dia sudah", "mereka sudah",
		"lu belum", "lo belum", "kamu belum", "dia belum", "mereka belum",
		"lu lagi", "lo lagi", "kamu lagi", "dia lagi", "mereka lagi",
		"lu juga", "lo juga", "kamu juga", "dia juga", "mereka juga",
	},
}

var keywordUangSlang map[string]float64 = map[string]float64{
	"gocap":    50000,
	"gocapan":  50000,
	"goban":    50000,
	"gobanan":  50000,
	"cepek":    100000,
	"cepekan":  100000,
	"ceban":    10000,
	"cebanan":  10000,
	"goceng":   5000,
	"gocengan": 5000,
	"seceng":   1000,
	"secengan": 1000,
	"gopek":    500,
	"gopekan":  500,
	"gopul":    20000,
	"gopulan":  20000,

	// Variasi ejaan / typo / gaul kasual yang sering muncul di chat
	"gocapnya":  50000,
	"gobannya":  50000,
	"cepeknya":  100000,
	"cebannya":  10000,
	"gocengnya": 5000,
	"secengnya": 1000,
	"gopeknya":  500,
	"gopulnya":  20000,
	"gopek an":  500,
	"cepek an":  100000,
	"ceban an":  10000,
	"goceng an": 5000,
	"seceng an": 1000,
	"gocap an":  50000,
	"goban an":  50000,
	"gopul an":  20000,

	// Istilah gaul / slang lain yang menunjuk nominal spesifik di Indonesia
	"selembar merah": 100000,
	"lembar merah":   100000,
	"merahan":        100000,
	"selembar biru":  50000,
	"lembar biru":    50000,
	"biruan":         50000,
	"selembar hijau": 20000,
	"lembar hijau":   20000,
	"ijoan":          20000,
	"hijauan":        20000,
	"ungu":           75000,
	"lembar ungu":    75000,
	"selembar ungu":  75000,
	"coklat":         2000,
	"cokelat":        2000,
	"lembar coklat":  2000,
	"lembar cokelat": 2000,
	"abu-abu":        10000,
	"abu abu":        10000,
	"lembar abu-abu": 10000,
	"lembar abu abu": 10000,

	// Slang nominal besar / kiasan gaul (sehari-hari di tongkrongan / medsos)
	"segepok":      1000000,
	"gepokan":      1000000,
	"se-gepok":     1000000,
	"seabrek duit": 1000000,
	"secibuk":      100000,
	"secawan":      100000,
	"semangkok":    100000,
	"sepiring":     50000,
	"segelas":      10000,
	"secangkir":    5000,
}

var kataUang map[string]float64 = map[string]float64{
	// 1
	"satu":  1,
	"se":    1,
	"satuh": 1,

	// 2
	"dua":  2,
	"duwa": 2,
	"duo":  2,

	// 3
	"tiga": 3,
	"tigo": 3,
	"telu": 3,

	// 4
	"empat":  4,
	"ampat":  4,
	"papat":  4,
	"empatn": 4,

	// 5
	"lima":  5,
	"limo":  5,
	"liman": 5,

	// 6
	"enam": 6,
	"nam":  6,
	"enem": 6,

	// 7
	"tujuh": 7,
	"tuju":  7,
	"pitu":  7,

	// 8
	"delapan": 8,
	"lapan":   8,
	"wolu":    8,

	// 9
	"sembilan": 9,
	"sambilan": 9,
	"songo":    9,

	// 10
	"sepuluh": 10,
	"puluh":   10,
	"puluhan": 10,
}

var satuanUang map[string]float64 = map[string]float64{
	// Puluhan
	"puluh":   10,
	"puluhan": 10,
	"pluh":    10,

	// Ratusan
	"ratus":   100,
	"seratus": 100,
	"ratusan": 100,
	"ratuss":  100,

	// Ribuan
	"ribu":   1000,
	"seribu": 1000,
	"ribuan": 1000,
	"rebu":   1000,
	"serebu": 1000,
	"rebuan": 1000,
	"rb":     1000,
	"k":      1000,

	// Jutaan
	"juta":   1000000,
	"sejuta": 1000000,
	"jutaan": 1000000,
	"jt":     1000000,
	"jet":    1000000,
	"jeti":   1000000,
	"jti":    1000000,

	// Miliaran
	"miliar":   1000000000,
	"semiliar": 1000000000,
	"miliaran": 1000000000,
	"milyar":   1000000000,
	"semilyar": 1000000000,
	"milyaran": 1000000000,
	"m":        1000000000,
	"b":        1000000000,

	// Triliunan
	"triliun":   1000000000000,
	"setriliun": 1000000000000,
	"triliunan": 1000000000000,
	"t":         1000000000000,
}
var reAngkaUang = regexp.MustCompile(`(?i)\b(rp\.?\s*)?(\d{1,3}(?:\.\d{3})+(?:,\d{1,2})?|\d{1,3}(?:,\d{3})+(?:\.\d{1,2})?|\d+(?:[.,]\d{1,2})?)\s*([a-z]+)?\b`)

func normalizeText(text string, keepHyphen bool) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		if keepHyphen && r == '-' {
			return false
		}
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return " " + strings.Join(words, " ") + " "
}

func parseNominalToken(raw string) (float64, bool, bool) {
	hasDot := strings.Contains(raw, ".")
	hasComma := strings.Contains(raw, ",")
	hasThousands := false
	clean := raw

	switch {
	case hasDot && hasComma:
		hasThousands = true
		if strings.LastIndex(raw, ",") > strings.LastIndex(raw, ".") {
			// Format ID: 50.000,50
			clean = strings.ReplaceAll(raw, ".", "")
			clean = strings.ReplaceAll(clean, ",", ".")
		} else {
			// Format US: 50,000.50
			clean = strings.ReplaceAll(raw, ",", "")
		}
	case hasDot:
		if strings.Count(raw, ".") > 1 || len(raw)-strings.LastIndex(raw, ".")-1 == 3 {
			hasThousands = true
			clean = strings.ReplaceAll(raw, ".", "")
		}
	case hasComma:
		if strings.Count(raw, ",") > 1 || len(raw)-strings.LastIndex(raw, ",")-1 == 3 {
			hasThousands = true
			clean = strings.ReplaceAll(raw, ",", "")
		} else {
			clean = strings.ReplaceAll(raw, ",", ".")
		}
	}

	val, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0, false, false
	}
	return val, hasThousands, true
}

func detectUangAngka(text string) (marked *float64, bare *float64) {
	for _, m := range reAngkaUang.FindAllStringSubmatch(text, -1) {
		hasRp := m[1] != ""
		rawNum := m[2]
		unitWord := strings.ToLower(m[3])

		// Lewati nomor HP (awalan 0) atau no. rekening (10+ digit polos)
		if !hasRp && !strings.ContainsAny(rawNum, ".,") {
			if strings.HasPrefix(rawNum, "0") || len(rawNum) >= 10 {
				continue
			}
		}

		val, hasThousands, ok := parseNominalToken(rawNum)
		if !ok || val == 0 {
			continue
		}

		unit := satuanUang[unitWord]
		hasUnit := unit != 0
		if hasUnit {
			val *= unit
		}

		if hasRp || hasUnit || hasThousands {
			if marked == nil {
				v := val
				marked = &v
			}
			continue
		}

		if bare == nil || val > *bare {
			v := val
			bare = &v
		}
	}
	return marked, bare
}

func detectUangSlang(text string) *float64 {
	padded := normalizeText(text, true)

	for kw, nominal := range keywordUangSlang {
		if strings.Contains(padded, " "+strings.ToLower(kw)+" ") {
			v := nominal
			return &v
		}
	}
	return nil
}

func detectUangKata(text string) *float64 {
	words := strings.Fields(normalizeText(text, false))
	var (
		total, section, current float64
		hasUnit                 bool
	)

	commit := func() *float64 {
		res := total + section + current
		if hasUnit && res > 0 {
			return &res
		}
		total, section, current, hasUnit = 0, 0, 0, false
		return nil
	}

	for _, w := range words {
		if u := satuanUang[w]; u != 0 {
			if section == 0 && current == 0 && strings.HasPrefix(w, "se") {
				if u >= 1000 {
					total += u
				} else {
					section += u
				}
				hasUnit = true
				continue
			}
			if section > 0 || current > 0 {
				if u >= 1000 {
					total += (section + current) * u
					section, current = 0, 0
				} else {
					if current == 0 {
						current = 1
					}
					section += current * u
					current = 0
				}
				hasUnit = true
				continue
			}
		}

		if n := kataUang[w]; n != 0 {
			current += n
			continue
		}

		if res := commit(); res != nil {
			return res
		}
	}

	return commit()
}

func detectNominal(text string) *float64 {
	marked, bare := detectUangAngka(text)
	if marked != nil {
		return marked
	}
	if slang := detectUangSlang(text); slang != nil {
		return slang
	}
	if kata := detectUangKata(text); kata != nil {
		return kata
	}
	return bare
}

func TransactionClassification(m *ms_models.Message) *pg_models.Transaction {
	padded := normalizeText(*m.Text, false)

	var selfScore, otherScore int
	for _, kw := range KeywordPenunjuk[true] {
		if strings.Contains(padded, " "+kw+" ") {
			selfScore++
		}
	}
	for _, kw := range KeywordPenunjuk[false] {
		if strings.Contains(padded, " "+kw+" ") {
			otherScore++
		}
	}

	incomeScore, expenseScore := selfScore, otherScore
	if !*m.IsFromMe {
		incomeScore, expenseScore = otherScore, selfScore
	}

	txType := models_enums.Expense
	if incomeScore > expenseScore {
		txType = models_enums.Income
	}

	amount := detectNominal(*m.Text)
	currency := "IDR"
	idMessage := *m.UserID + *m.WAMessageID

	userId, err := uuid.Parse(*m.UserID)
	if err != nil {
		fmt.Println("UUID tidak valid:", err)
		return nil
	}

	now := time.Now()
	transactionId := uuid.New()
	tsid := transactionId.String()

	var amnt float64 = 0
	if amount != nil {
		amnt = *amount
	}

	var Transaksi pg_models.Transaction = pg_models.Transaction{
		ID:              transactionId,
		UserID:          userId,
		Type:            &txType,
		Amount:          amnt,
		TransactionDate: &now,
		Counterparty:    m.SenderName,
		Currency:        &currency,
		SourceMessageID: &idMessage,
	}

	m.TransactionID = &tsid

	return &Transaksi
}
