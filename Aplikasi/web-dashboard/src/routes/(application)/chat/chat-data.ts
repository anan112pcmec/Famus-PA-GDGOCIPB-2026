export type ChatCategory = 'Personal' | 'Grup' | 'Komunitas';

export interface ChatMessageItem {
	text: string;
	fromMe: boolean;
	bg: string;
	border: string;
	metaLeft?: string;
	metaRight?: string;
	metaColor?: string;
}

export interface ChatListMeta {
	id: string;
	name: string;
	bg: string;
	badge: string;
	badgeBg: string;
	badgeColor: string;
	preview: string;
	meta: string;
	metaColor: string;
}

export interface ChatRoom {
	id: string;
	num: number;
	name: string;
	subtitle: string;
	badge: string;
	badgeBg: string;
	badgeColor: string;
	category: ChatCategory;
	inList: boolean;
	listMeta: ChatListMeta | null;
	messages: ChatMessageItem[];
}

export const CHAT_ROOMS: ChatRoom[] = [
  {
    "id": "k1",
    "num": 1,
    "name": "Adik",
    "subtitle": "FAMILY · ANCAMAN",
    "badge": "26",
    "badgeBg": "#b91c1c",
    "badgeColor": "#fff",
    "inList": true,
    "listMeta": {
      "id": "k1",
      "name": "Adik",
      "bg": "#fee2e2",
      "badge": "26",
      "badgeBg": "#b91c1c",
      "badgeColor": "#fff",
      "preview": "Dia ngancam kalau aku teriak, tolong jemput sekarang",
      "meta": "URGENT · FAMILY · ANCAMAN",
      "metaColor": "#991b1b"
    },
    "messages": [
      {
        "text": "kakkk",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df",
        "metaLeft": "Adik · 07.12",
        "metaRight": "skor 1",
        "metaColor": "#14532d"
      },
      {
        "text": "wkwkwk liat ini kucing masuk kulkas",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df",
        "metaLeft": "Adik · 07.12",
        "metaRight": "skor 1",
        "metaColor": "#14532d"
      },
      {
        "text": "ngapain dah itu kucing",
        "fromMe": true,
        "bg": "#ffffff",
        "border": "1px solid #dde3df",
        "metaLeft": "Kamu · 07.20",
        "metaRight": "skor 1",
        "metaColor": "#14532d"
      },
      {
        "text": "gatau, kepanasan kali",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df",
        "metaLeft": "Adik · 07.21",
        "metaRight": "skor 1",
        "metaColor": "#14532d"
      },
      {
        "text": "kak ibu nyuruh beli galon pas pulang",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba",
        "metaLeft": "Adik · 09.45",
        "metaRight": "skor 5",
        "metaColor": "#14532d"
      },
      {
        "text": "iya ntar",
        "fromMe": true,
        "bg": "#edfdf3",
        "border": "1px solid #d5f2df",
        "metaLeft": "Kamu · 09.50",
        "metaRight": "skor 3",
        "metaColor": "#14532d"
      },
      {
        "text": "sama gas 3kg",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba",
        "metaLeft": "Adik · 09.50",
        "metaRight": "skor 5",
        "metaColor": "#14532d"
      },
      {
        "text": "kak SPP aku jatuh tempo besok, 450rb",
        "fromMe": false,
        "bg": "#9fe9ba",
        "border": "1px solid #137437",
        "metaLeft": "Adik · 11.03",
        "metaRight": "skor 8",
        "metaColor": "#14532d"
      },
      {
        "text": "kata TU kalo telat ga bisa ikut ujian",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831",
        "metaLeft": "Adik · 11.03",
        "metaRight": "skor 9",
        "metaColor": "#14532d"
      },
      {
        "text": "oke siang ini aku transfer",
        "fromMe": true,
        "bg": "#b4efc9",
        "border": "1px solid #15803d",
        "metaLeft": "Kamu · 11.15",
        "metaRight": "skor 7",
        "metaColor": "#14532d"
      },
      {
        "text": "btw lu nonton bola ga semalem",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed",
        "metaLeft": "Adik · 12.30",
        "metaRight": "skor 2",
        "metaColor": "#14532d"
      },
      {
        "text": "kagak, ketiduran",
        "fromMe": true,
        "bg": "#ffffff",
        "border": "1px solid #dde3df",
        "metaLeft": "Kamu · 12.41",
        "metaRight": "skor 1",
        "metaColor": "#14532d"
      },
      {
        "text": "cupu",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df",
        "metaLeft": "Adik · 12.41",
        "metaRight": "skor 1",
        "metaColor": "#14532d"
      },
      {
        "text": "kak aku lagi ga enak perasaan akhir-akhir ini",
        "fromMe": false,
        "bg": "#b4efc9",
        "border": "1px solid #15803d",
        "metaLeft": "Adik · 15.02",
        "metaRight": "skor 7",
        "metaColor": "#14532d"
      },
      {
        "text": "ada cowok yang sering nungguin aku depan tempat les",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831",
        "metaLeft": "Adik · 15.03",
        "metaRight": "skor 9",
        "metaColor": "#14532d"
      },
      {
        "text": "hah siapa? sejak kapan?",
        "fromMe": true,
        "bg": "#9fe9ba",
        "border": "1px solid #137437",
        "metaLeft": "Kamu · 15.05",
        "metaRight": "skor 8",
        "metaColor": "#14532d"
      },
      {
        "text": "semingguan. aku ga kenal",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831",
        "metaLeft": "Adik · 15.06",
        "metaRight": "skor 9",
        "metaColor": "#14532d"
      },
      {
        "text": "eh pinjem charger lu ya nanti",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed",
        "metaLeft": "Adik · 15.40",
        "metaRight": "skor 2",
        "metaColor": "#14532d"
      },
      {
        "text": "ambil aja di kamar",
        "fromMe": true,
        "bg": "#ffffff",
        "border": "1px solid #dde3df",
        "metaLeft": "Kamu · 15.48",
        "metaRight": "skor 1",
        "metaColor": "#14532d"
      },
      {
        "text": "kak dia ada lagi",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c",
        "metaLeft": "Adik · 17.31",
        "metaRight": "URGENT · skor 10",
        "metaColor": "#7f1d1d"
      },
      {
        "text": "aku diikutin dari keluar les",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c",
        "metaLeft": "Adik · 17.31",
        "metaRight": "URGENT · skor 10",
        "metaColor": "#7f1d1d"
      },
      {
        "text": "dia ngancam kalau aku teriak",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c",
        "metaLeft": "Adik · 17.32",
        "metaRight": "URGENT · skor 10",
        "metaColor": "#7f1d1d"
      },
      {
        "text": "tolong jemput sekarang",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c",
        "metaLeft": "Adik · 17.32",
        "metaRight": "URGENT · skor 10",
        "metaColor": "#7f1d1d"
      },
      {
        "text": "aku di Indomaret depan SMP 5",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c",
        "metaLeft": "Adik · 17.33",
        "metaRight": "URGENT · skor 10",
        "metaColor": "#7f1d1d"
      },
      {
        "text": "masuk ke dalem, bilang ke kasirnya, jangan keluar",
        "fromMe": true,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c",
        "metaLeft": "Kamu · 17.33",
        "metaRight": "URGENT · skor 10",
        "metaColor": "#7f1d1d"
      },
      {
        "text": "aku telepon 110 sambil jalan ke sana, 10 menit",
        "fromMe": true,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c",
        "metaLeft": "Kamu · 17.34",
        "metaRight": "URGENT · skor 10",
        "metaColor": "#7f1d1d"
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k2",
    "num": 2,
    "name": "Ayah",
    "subtitle": "FAMILY · ANCAMAN",
    "badge": "3",
    "badgeBg": "#b91c1c",
    "badgeColor": "#fff",
    "inList": true,
    "listMeta": {
      "id": "k2",
      "name": "Ayah",
      "bg": "#fee2e2",
      "badge": "3",
      "badgeBg": "#b91c1c",
      "badgeColor": "#fff",
      "preview": "Dia bawa senjata, jangan pulang dulu",
      "meta": "URGENT · FAMILY · ANCAMAN",
      "metaColor": "#991b1b"
    },
    "messages": [
      {
        "text": "Ada orang gedor-gedor rumah dari tadi",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c"
      },
      {
        "text": "Dia bawa senjata, jangan pulang dulu",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c"
      },
      {
        "text": "Telepon polisi 110 sekarang Yah",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k3",
    "num": 3,
    "name": "Keluarga Inti",
    "subtitle": "FAMILY · ANCAMAN",
    "badge": "3",
    "badgeBg": "#b91c1c",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Kakak: Ada yang ngancam minta tebusan",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c"
      },
      {
        "text": "Kakak: Katanya adik sama dia",
        "fromMe": false,
        "bg": "#fee2e2",
        "border": "1px solid #b91c1c"
      },
      {
        "text": "Jangan transfer dulu, aku telepon adik",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Grup"
  },
  {
    "id": "k4",
    "num": 4,
    "name": "Dinda",
    "subtitle": "PARTNER · ANCAMAN",
    "badge": "3",
    "badgeBg": "#116831",
    "badgeColor": "#fff",
    "inList": true,
    "listMeta": {
      "id": "k4",
      "name": "Dinda",
      "bg": "#88e2a9",
      "badge": "3",
      "badgeBg": "#116831",
      "badgeColor": "#fff",
      "preview": "Dia bilang mau sebar foto aku, aku takut",
      "meta": "PARTNER · ANCAMAN",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Ada nomor asing neror aku terus",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831"
      },
      {
        "text": "Dia bilang mau sebar foto aku, aku takut",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831"
      },
      {
        "text": "Jangan dibales, screenshot semua. Kita lapor ya",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k5",
    "num": 5,
    "name": "Pak Hendra",
    "subtitle": "PRODUCTIVE · ANCAMAN",
    "badge": "3",
    "badgeBg": "#116831",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Ada klien yang ngancam tim kita",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831"
      },
      {
        "text": "Dia bilang mau datengin kantor besok",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831"
      },
      {
        "text": "Saya kabari security pak",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k6",
    "num": 6,
    "name": "Tim Gudang",
    "subtitle": "WORK_PARTNER · ANCAMAN",
    "badge": "3",
    "badgeBg": "#116831",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Yoga: Gw diintimidasi supplier",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831"
      },
      {
        "text": "Yoga: Dia tau alamat rumah gw",
        "fromMe": false,
        "bg": "#88e2a9",
        "border": "1px solid #116831"
      },
      {
        "text": "Simpan buktinya, kita lapor",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Grup"
  },
  {
    "id": "k7",
    "num": 7,
    "name": "Raka",
    "subtitle": "PRODUCTIVE · PEKERJAAN",
    "badge": "3",
    "badgeBg": "#137437",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Bro, revisinya udah?",
        "fromMe": false,
        "bg": "#9fe9ba",
        "border": "1px solid #137437"
      },
      {
        "text": "Bisa kirim sebelum jam 3?",
        "fromMe": false,
        "bg": "#9fe9ba",
        "border": "1px solid #137437"
      },
      {
        "text": "Lagi dikerjain",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k8",
    "num": 8,
    "name": "Grup Proyek KP",
    "subtitle": "PRODUCTIVE · PEKERJAAN",
    "badge": "3",
    "badgeBg": "#137437",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Fajar: Dosen majuin deadline",
        "fromMe": false,
        "bg": "#9fe9ba",
        "border": "1px solid #137437"
      },
      {
        "text": "Fajar: Laporan final malam ini jam 9",
        "fromMe": false,
        "bg": "#9fe9ba",
        "border": "1px solid #137437"
      },
      {
        "text": "Oke gw beresin bab 4",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Grup"
  },
  {
    "id": "k9",
    "num": 9,
    "name": "Mbak Rina HR",
    "subtitle": "WORK_PARTNER · PEKERJAAN",
    "badge": "3",
    "badgeBg": "#137437",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Besok interview user jam 10",
        "fromMe": false,
        "bg": "#9fe9ba",
        "border": "1px solid #137437"
      },
      {
        "text": "Tolong konfirmasi kehadiran ya",
        "fromMe": false,
        "bg": "#9fe9ba",
        "border": "1px solid #137437"
      },
      {
        "text": "Siap mbak, hadir",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k10",
    "num": 10,
    "name": "Ibu",
    "subtitle": "FAMILY · CURHAT",
    "badge": "3",
    "badgeBg": "#15803d",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Nak, ibu kepikiran kamu akhir-akhir ini",
        "fromMe": false,
        "bg": "#b4efc9",
        "border": "1px solid #15803d"
      },
      {
        "text": "Kamu jarang pulang, ibu kangen",
        "fromMe": false,
        "bg": "#b4efc9",
        "border": "1px solid #15803d"
      },
      {
        "text": "Minggu ini aku pulang ya Bu",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k11",
    "num": 11,
    "name": "Sayang",
    "subtitle": "PARTNER · CURHAT",
    "badge": "3",
    "badgeBg": "#15803d",
    "badgeColor": "#fff",
    "inList": true,
    "listMeta": {
      "id": "k11",
      "name": "Sayang",
      "bg": "#b4efc9",
      "badge": "3",
      "badgeBg": "#15803d",
      "badgeColor": "#fff",
      "preview": "Pengen cerita sama kamu nanti malem",
      "meta": "PARTNER · CURHAT",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Hari ini aku dimarahin atasan",
        "fromMe": false,
        "bg": "#b4efc9",
        "border": "1px solid #15803d"
      },
      {
        "text": "Pengen cerita sama kamu nanti malem",
        "fromMe": false,
        "bg": "#b4efc9",
        "border": "1px solid #15803d"
      },
      {
        "text": "Nanti aku telepon ya",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k12",
    "num": 12,
    "name": "Dosen Pembimbing",
    "subtitle": "FRIEND · PEKERJAAN",
    "badge": "3",
    "badgeBg": "#15803d",
    "badgeColor": "#fff",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Draft kamu sudah saya baca",
        "fromMe": false,
        "bg": "#b4efc9",
        "border": "1px solid #15803d"
      },
      {
        "text": "Bimbingan Jumat jam 1 ya",
        "fromMe": false,
        "bg": "#b4efc9",
        "border": "1px solid #15803d"
      },
      {
        "text": "Baik Pak, terima kasih",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k13",
    "num": 13,
    "name": "Toko Sinar",
    "subtitle": "TRANSACTIONAL · TRANSAKSIONAL",
    "badge": "3",
    "badgeBg": "#7fd6a0",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k13",
      "name": "Toko Sinar",
      "bg": "#c6f4d6",
      "badge": "3",
      "badgeBg": "#7fd6a0",
      "badgeColor": "#14532d",
      "preview": "Totalnya 180rb, ditunggu pembayarannya",
      "meta": "TRANSACTIONAL · TRANSAKSIONAL",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Pesanannya sudah siap kak",
        "fromMe": false,
        "bg": "#c6f4d6",
        "border": "1px solid #7fd6a0"
      },
      {
        "text": "Totalnya 180rb, ditunggu pembayarannya",
        "fromMe": false,
        "bg": "#c6f4d6",
        "border": "1px solid #7fd6a0"
      },
      {
        "text": "Siap, sore aku transfer",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k14",
    "num": 14,
    "name": "Keluarga Besar",
    "subtitle": "FAMILY · BIASA",
    "badge": "3",
    "badgeBg": "#7fd6a0",
    "badgeColor": "#14532d",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Ibu: Minggu kumpul di rumah ya",
        "fromMe": false,
        "bg": "#c6f4d6",
        "border": "1px solid #7fd6a0"
      },
      {
        "text": "Tante: Aku bawa rendang",
        "fromMe": false,
        "bg": "#c6f4d6",
        "border": "1px solid #7fd6a0"
      },
      {
        "text": "Siap, Bu",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Grup"
  },
  {
    "id": "k15",
    "num": 15,
    "name": "Geng Futsal",
    "subtitle": "FRIEND · TRANSAKSIONAL",
    "badge": "3",
    "badgeBg": "#7fd6a0",
    "badgeColor": "#14532d",
    "inList": false,
    "listMeta": null,
    "messages": [
      {
        "text": "Aldi: Patungan lapangan 50rb",
        "fromMe": false,
        "bg": "#c6f4d6",
        "border": "1px solid #7fd6a0"
      },
      {
        "text": "Aldi: Transfer ke gw ya",
        "fromMe": false,
        "bg": "#c6f4d6",
        "border": "1px solid #7fd6a0"
      },
      {
        "text": "Udah gw transfer",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Grup"
  },
  {
    "id": "k16",
    "num": 16,
    "name": "Bimo",
    "subtitle": "FRIEND · CURHAT",
    "badge": "3",
    "badgeBg": "#a3e2ba",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k16",
      "name": "Bimo",
      "bg": "#d5f8e1",
      "badge": "3",
      "badgeBg": "#a3e2ba",
      "badgeColor": "#14532d",
      "preview": "Kayaknya gw mau resign deh",
      "meta": "FRIEND · CURHAT",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Capek banget gw minggu ini",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba"
      },
      {
        "text": "Kayaknya gw mau resign deh",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba"
      },
      {
        "text": "Kenapa bro? Cerita aja",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k17",
    "num": 17,
    "name": "CS Internet",
    "subtitle": "TRANSACTIONAL · CURHAT",
    "badge": "3",
    "badgeBg": "#a3e2ba",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k17",
      "name": "CS Internet",
      "bg": "#d5f8e1",
      "badge": "3",
      "badgeBg": "#a3e2ba",
      "badgeColor": "#14532d",
      "preview": "Kami paham ini sangat merepotkan",
      "meta": "TRANSACTIONAL · CURHAT",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Mohon maaf atas gangguannya kak",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba"
      },
      {
        "text": "Kami paham ini sangat merepotkan",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba"
      },
      {
        "text": "Udah 3 hari mati mas",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k18",
    "num": 18,
    "name": "Lala",
    "subtitle": "FRIEND · CURHAT",
    "badge": "3",
    "badgeBg": "#a3e2ba",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k18",
      "name": "Lala",
      "bg": "#d5f8e1",
      "badge": "3",
      "badgeBg": "#a3e2ba",
      "badgeColor": "#14532d",
      "preview": "Menurut lu gimana",
      "meta": "FRIEND · CURHAT",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Gw bingung mau lanjut S2 apa kerja",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba"
      },
      {
        "text": "Menurut lu gimana",
        "fromMe": false,
        "bg": "#d5f8e1",
        "border": "1px solid #a3e2ba"
      },
      {
        "text": "Lu paling pengennya apa?",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k19",
    "num": 19,
    "name": "Alumni 2025",
    "subtitle": "FRIEND · BIASA",
    "badge": "3",
    "badgeBg": "#bfebcf",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k19",
      "name": "Alumni 2025",
      "bg": "#e2fbeb",
      "badge": "3",
      "badgeBg": "#bfebcf",
      "badgeColor": "#14532d",
      "preview": "Sari: Gw ikut, di mana?",
      "meta": "FRIEND · BIASA",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Dimas: Ada yang ikut reuni?",
        "fromMe": false,
        "bg": "#e2fbeb",
        "border": "1px solid #bfebcf"
      },
      {
        "text": "Sari: Gw ikut, di mana?",
        "fromMe": false,
        "bg": "#e2fbeb",
        "border": "1px solid #bfebcf"
      },
      {
        "text": "Liat jadwal dulu",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Komunitas"
  },
  {
    "id": "k20",
    "num": 20,
    "name": "Kurir JNE",
    "subtitle": "TRANSACTIONAL · BIASA",
    "badge": "3",
    "badgeBg": "#bfebcf",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k20",
      "name": "Kurir JNE",
      "bg": "#e2fbeb",
      "badge": "3",
      "badgeBg": "#bfebcf",
      "badgeColor": "#14532d",
      "preview": "Saya sudah di depan gang",
      "meta": "TRANSACTIONAL · BIASA",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Paket atas nama kakak ya",
        "fromMe": false,
        "bg": "#e2fbeb",
        "border": "1px solid #bfebcf"
      },
      {
        "text": "Saya sudah di depan gang",
        "fromMe": false,
        "bg": "#e2fbeb",
        "border": "1px solid #bfebcf"
      },
      {
        "text": "Titip di satpam aja mas",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k21",
    "num": 21,
    "name": "Info Loker Kantor",
    "subtitle": "PRODUCTIVE · SPAM",
    "badge": "2",
    "badgeBg": "#bfebcf",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k21",
      "name": "Info Loker Kantor",
      "bg": "#e2fbeb",
      "badge": "2",
      "badgeBg": "#bfebcf",
      "badgeColor": "#14532d",
      "preview": "Sebarkan ke 10 grup ya",
      "meta": "PRODUCTIVE · SPAM",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "SHARE SHARE SHARE",
        "fromMe": false,
        "bg": "#e2fbeb",
        "border": "1px solid #bfebcf"
      },
      {
        "text": "Sebarkan ke 10 grup ya",
        "fromMe": false,
        "bg": "#e2fbeb",
        "border": "1px solid #bfebcf"
      }
    ],
    "category": "Grup"
  },
  {
    "id": "k22",
    "num": 22,
    "name": "Promo Toko Jaya",
    "subtitle": "TRANSACTIONAL · SPAM",
    "badge": "2",
    "badgeBg": "#d5f2df",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k22",
      "name": "Promo Toko Jaya",
      "bg": "#edfdf3",
      "badge": "2",
      "badgeBg": "#d5f2df",
      "badgeColor": "#14532d",
      "preview": "Diskon 70% semua produk, buruan",
      "meta": "TRANSACTIONAL · SPAM",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "FLASH SALE 12.12 lanjut!",
        "fromMe": false,
        "bg": "#edfdf3",
        "border": "1px solid #d5f2df"
      },
      {
        "text": "Diskon 70% semua produk, buruan",
        "fromMe": false,
        "bg": "#edfdf3",
        "border": "1px solid #d5f2df"
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k23",
    "num": 23,
    "name": "Anak SMA 3",
    "subtitle": "FRIEND · SPAM",
    "badge": "2",
    "badgeBg": "#d5f2df",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k23",
      "name": "Anak SMA 3",
      "bg": "#edfdf3",
      "badge": "2",
      "badgeBg": "#d5f2df",
      "badgeColor": "#14532d",
      "preview": "wkwkwkwkwkwkwk",
      "meta": "FRIEND · SPAM",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "wkwkwkwkwk",
        "fromMe": false,
        "bg": "#edfdf3",
        "border": "1px solid #d5f2df"
      },
      {
        "text": "wkwkwkwkwkwkwk",
        "fromMe": false,
        "bg": "#edfdf3",
        "border": "1px solid #d5f2df"
      }
    ],
    "category": "Grup"
  },
  {
    "id": "k24",
    "num": 24,
    "name": "+62 813-xxxx-7741",
    "subtitle": "UNKNOWN · CURHAT",
    "badge": "2",
    "badgeBg": "#d5f2df",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k24",
      "name": "+62 813-xxxx-7741",
      "bg": "#edfdf3",
      "badge": "2",
      "badgeBg": "#d5f2df",
      "badgeColor": "#14532d",
      "preview": "Boleh cerita nggak",
      "meta": "UNKNOWN · CURHAT",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Kak aku lagi sedih banget",
        "fromMe": false,
        "bg": "#edfdf3",
        "border": "1px solid #d5f2df"
      },
      {
        "text": "Boleh cerita nggak",
        "fromMe": false,
        "bg": "#edfdf3",
        "border": "1px solid #d5f2df"
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k25",
    "num": 25,
    "name": "+62 857-xxxx-3390",
    "subtitle": "UNKNOWN · BIASA",
    "badge": "3",
    "badgeBg": "#e7f8ed",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k25",
      "name": "+62 857-xxxx-3390",
      "bg": "#f6fef9",
      "badge": "3",
      "badgeBg": "#e7f8ed",
      "badgeColor": "#14532d",
      "preview": "Ini nomornya Andi bukan?",
      "meta": "UNKNOWN · BIASA",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "P",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed"
      },
      {
        "text": "Ini nomornya Andi bukan?",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed"
      },
      {
        "text": "Bukan, salah sambung",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k26",
    "num": 26,
    "name": "+62 821-xxxx-0912",
    "subtitle": "UNKNOWN · BIASA",
    "badge": "3",
    "badgeBg": "#e7f8ed",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k26",
      "name": "+62 821-xxxx-0912",
      "bg": "#f6fef9",
      "badge": "3",
      "badgeBg": "#e7f8ed",
      "badgeColor": "#14532d",
      "preview": "Save ya, ini Budi",
      "meta": "UNKNOWN · BIASA",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Halo",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed"
      },
      {
        "text": "Save ya, ini Budi",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed"
      },
      {
        "text": "Budi mana ya?",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k27",
    "num": 27,
    "name": "+62 878-xxxx-5566",
    "subtitle": "UNKNOWN · BIASA",
    "badge": "3",
    "badgeBg": "#e7f8ed",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k27",
      "name": "+62 878-xxxx-5566",
      "bg": "#f6fef9",
      "badge": "3",
      "badgeBg": "#e7f8ed",
      "badgeColor": "#14532d",
      "preview": "Masih jual motornya?",
      "meta": "UNKNOWN · BIASA",
      "metaColor": "#14532d"
    },
    "messages": [
      {
        "text": "Assalamualaikum",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed"
      },
      {
        "text": "Masih jual motornya?",
        "fromMe": false,
        "bg": "#f6fef9",
        "border": "1px solid #e7f8ed"
      },
      {
        "text": "Salah nomor kak",
        "fromMe": true,
        "bg": "#fff",
        "border": ""
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k28",
    "num": 28,
    "name": "+62 8xx-1122",
    "subtitle": "UNKNOWN · SPAM",
    "badge": "2",
    "badgeBg": "#f3f4f6",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k28",
      "name": "+62 8xx-1122",
      "bg": "#ffffff",
      "badge": "2",
      "badgeBg": "#f3f4f6",
      "badgeColor": "#14532d",
      "preview": "Join grup cuan harian cuan harian cuan harian",
      "meta": "UNKNOWN · SPAM",
      "metaColor": "#4b5563"
    },
    "messages": [
      {
        "text": "INFO INFO INFO",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df"
      },
      {
        "text": "Join grup cuan harian cuan harian cuan harian",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df"
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k29",
    "num": 29,
    "name": "+62 895-xxxx-2048",
    "subtitle": "UNKNOWN · SPAM",
    "badge": "2",
    "badgeBg": "#f3f4f6",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k29",
      "name": "+62 895-xxxx-2048",
      "bg": "#ffffff",
      "badge": "2",
      "badgeBg": "#f3f4f6",
      "badgeColor": "#14532d",
      "preview": "Tanpa jaminan tanpa survei",
      "meta": "UNKNOWN · SPAM",
      "metaColor": "#4b5563"
    },
    "messages": [
      {
        "text": "PINJAMAN CEPAT CAIR",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df"
      },
      {
        "text": "Tanpa jaminan tanpa survei",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df"
      }
    ],
    "category": "Personal"
  },
  {
    "id": "k30",
    "num": 30,
    "name": "+62 838-xxxx-9903",
    "subtitle": "UNKNOWN · SPAM",
    "badge": "2",
    "badgeBg": "#f3f4f6",
    "badgeColor": "#14532d",
    "inList": true,
    "listMeta": {
      "id": "k30",
      "name": "+62 838-xxxx-9903",
      "bg": "#ffffff",
      "badge": "2",
      "badgeBg": "#f3f4f6",
      "badgeColor": "#14532d",
      "preview": "Selamat anda terpilih selamat anda terpilih",
      "meta": "UNKNOWN · SPAM",
      "metaColor": "#4b5563"
    },
    "messages": [
      {
        "text": "Selamat anda terpilih",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df"
      },
      {
        "text": "Selamat anda terpilih selamat anda terpilih",
        "fromMe": false,
        "bg": "#ffffff",
        "border": "1px solid #dde3df"
      }
    ],
    "category": "Personal"
  }
];
