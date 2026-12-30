import {
	KebijakanBlueprint,
	type KebijakanControlCard,
	type KebijakanPasal,
	type KebijakanViewState
} from './blueprint';

export class KebijakanPageState {
	blueprint = new KebijakanBlueprint();
	view = $state<KebijakanViewState>({
		agreed: false
	});

	readonly controls: KebijakanControlCard[] = [
		{
			title: 'Pengamatan chat',
			description: 'Pilih kontak, grup, atau komunitas yang dikecualikan'
		},
		{
			title: 'Tangkap file media',
			description: 'Nonaktif secara default, kamu yang menyalakan'
		},
		{
			title: 'Catat transaksi',
			description: 'Butuh izin media aktif + izin transaksi'
		},
		{
			title: 'Cabut izin',
			description: 'Ubah atau putus koneksi kapan saja'
		}
	];

	readonly pasalList: KebijakanPasal[] = [
		{
			number: 'Pasal 1',
			title: 'Non-dominasi & kendali pengguna',
			points: [
				'Murot-SCA bekerja sebagai asisten pendukung berbasis kolaborasi manusia dan AI, bukan pengambil alih penuh akun atau komunikasi pribadi kamu.',
				'Kamu berhak mengaktifkan atau menonaktifkan bot WhatsApp maupun fitur tertentu kapan saja.'
			],
			legalRefs: [
				{
					label: 'UU PDP Pasal 20',
					detail: 'pemrosesan data pribadi wajib berdasarkan persetujuan yang sah dari pemilik data.'
				}
			]
		},
		{
			number: 'Pasal 2',
			title: 'Pengamatan chat & pengecualian ruang obrolan',
			points: [
				'Pengamatan, klasifikasi, peringkasan, dan pengindeksan chat hanya berjalan sesuai izin dan cakupan yang kamu pilih.',
				'Kamu bebas menentukan kontak personal, grup, atau komunitas mana yang tidak boleh diawasi atau diproses lebih lanjut.'
			],
			legalRefs: [
				{
					label: 'UU PDP Pasal 20',
					detail: 'persetujuan eksplisit untuk tujuan tertentu.'
				},
				{
					label: 'UU PDP Pasal 21',
					detail: 'cakupan pemrosesan disampaikan jelas dan transparan.'
				}
			]
		},
		{
			number: 'Pasal 3',
			title: 'Penangkapan media & pencatatan transaksi',
			points: [
				'Secara default, penangkapan file media (.jpg, .jpeg, .png, .webp, .pdf, .ogg, .opus, .mp3, .m4a, .mp4) nonaktif dan harus kamu aktifkan sendiri di Pengaturan.',
				'Sistem tidak memproses atau menghitung pemasukan dan pengeluaran dari file transaksi (.jpg, .jpeg, .png, .webp, .pdf) tanpa izin eksplisit darimu dan tanpa izin penangkapan media yang sudah aktif.',
				'Kamu bisa mengaktifkan atau menonaktifkan izin penangkapan media dan pencatatan transaksi kapan saja lewat Pengaturan.'
			],
			legalRefs: [
				{
					label: 'UU PDP Pasal 20',
					detail: 'izin eksplisit sebelum data diproses.'
				},
				{
					label: 'UU PDP Pasal 21',
					detail: 'tujuan dan jenis data disampaikan sebelum diproses.'
				}
			]
		},
		{
			number: 'Pasal 4',
			title: 'Kerahasiaan, pembatasan pemrosesan & hak penarikan izin',
			points: [
				'Data, file media, atau ruang obrolan yang kamu batasi diperlakukan sesuai tingkat privasi pilihanmu, tanpa dialihkan di luar batas izin.',
				'Kamu dapat mengubah preferensi, memperbarui batasan, atau mencabut koneksi dan izin sistem kapan saja.'
			],
			legalRefs: [
				{
					label: 'UU PDP Pasal 7 & 8',
					detail: 'hak menarik persetujuan dan mengajukan keberatan.'
				},
				{
					label: 'PP PSTE (PP 71/2019)',
					detail: 'kewajiban menjaga kerahasiaan dan tata kelola perlindungan data.'
				}
			]
		},
		{
			number: 'Pasal 5',
			title: 'Komitmen non-intervensi & larangan mengintip oleh admin',
			points: [
				'Admin dan pengelola Murot-SCA berkomitmen penuh untuk tidak mengintip, membuka, atau memantau isi chat maupun file media pengguna mana pun.',
				'Pemeliharaan sistem dan pengelolaan infrastruktur dilakukan tanpa menjadikan percakapan pribadi atau file media sebagai objek pengintipan atau kepentingan pengelola.'
			],
			legalRefs: [
				{
					label: 'UU ITE (UU 11/2008 jo. UU 19/2016 dan UU 1/2024)',
					detail: 'larangan akses atau intersepsi ilegal tanpa hak.'
				},
				{
					label: 'PP PSTE (PP 71/2019)',
					detail: 'kewajiban menjaga keamanan, keandalan, dan kerahasiaan sistem elektronik.'
				}
			]
		}
	];

	get canProceed(): boolean {
		return this.blueprint.canProceed(this.view);
	}

	setAgreed(value: boolean) {
		this.blueprint.setAgreed(this.view, value);
	}

	toggleAgreed() {
		this.blueprint.toggleAgreed(this.view);
	}
}
