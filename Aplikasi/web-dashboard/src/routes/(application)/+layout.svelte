<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { globalState } from '#lib/state/global.svelte.ts';

	let { children }: { children: Snippet } = $props();

	const currentPath = $derived(page.url.pathname.replace(/\/+$/, '') || '/');
	const isPairing = $derived(currentPath === '/pairing');
	const isFixedViewport = $derived(currentPath === '/chat' || currentPath === '/chat-ai');

	const navItems = $derived([
		{ href: '/ringkasan', label: 'Ringkasan', active: currentPath === '/ringkasan' },
		{ href: '/chat', label: 'Chat', active: currentPath === '/chat' },
		{ href: '/relasi', label: 'Relasi', active: currentPath === '/relasi' },
		{ href: '/keuangan', label: 'Keuangan', active: currentPath === '/keuangan' },
		{ href: '/asisten', label: 'Asisten', active: currentPath === '/asisten' || currentPath === '/chat-ai' },
		{ href: '/prompt', label: 'Prompt', active: currentPath === '/prompt' },
		{
			href: '/pengaturan',
			label: isPairing ? 'Atur' : 'Pengaturan',
			active: currentPath === '/pengaturan' || currentPath === '/kredensial'
		}
	]);
</script>

<div
	class="flex min-h-screen w-full flex-row bg-murot-bg font-sans text-murot-ink {isFixedViewport ? 'h-screen overflow-hidden' : ''}"
>
	<nav
		aria-label="Navigasi aplikasi"
		class="box-border flex w-[180px] flex-none flex-col gap-1 border-r border-murot-border bg-white px-3 py-5"
	>
		<a
			href="/pairing"
			class="px-3 pb-3 text-[16px] font-bold text-murot-ink no-underline hover:text-murot-ink"
		>
			Murot-PA
		</a>

		{#each navItems as item (item.href)}
			<a
				href={item.href}
				class="murot-nav-link {isPairing ? 'min-h-0 p-3' : ''}"
				class:active={item.active}
			>
				{item.label}
			</a>
		{/each}

		<div class="mt-auto flex flex-col gap-1 border-t border-murot-surface-muted p-3 text-[11px] text-murot-muted">
			<a
				href="/pairing"
				class="font-bold no-underline {globalState.pairingStatus === 'Paired' ? 'text-murot-primary hover:text-murot-primary' : 'text-murot-warn hover:text-murot-warn'}"
			>
				● {globalState.pairingStatus}
			</a>
			<span class="truncate" title={globalState.credential.email}>
				{globalState.credential.email}
			</span>
		</div>
	</nav>

	<main class="flex min-h-0 min-w-0 flex-1 flex-col {isFixedViewport ? 'overflow-hidden' : ''}">
		{@render children()}
	</main>
</div>
