// Satu sumber untuk menu sidebar. Tambah halaman baru cukup di sini + buat foldernya di routes/(app).
export const navItems = [
	{ href: '/', label: 'Ringkasan' },
	{ href: '/chats', label: 'Chat' },
	{ href: '/priority', label: 'Prioritas' },
	{ href: '/finance', label: 'Keuangan' },
	{ href: '/activity', label: 'Keaktifan' },
	{ href: '/assistant', label: 'Asisten' },
	{ href: '/pairing', label: 'Pairing WhatsApp' },
	{ href: '/settings', label: 'Pengaturan' }
] as const;
