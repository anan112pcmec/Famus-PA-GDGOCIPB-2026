<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { BotWhatsappState, UsersDataState } from '#lib/state/global.svelte.ts';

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
		class="box-border flex w-[180px] flex-none flex-col gap-1 border-r border-murot-border bg-white px-3 py-5 md:w-[205px]"
	>
		<a
			href="/pairing"
			class="px-3 pb-3 text-[16px] font-bold text-murot-ink no-underline hover:text-murot-ink"
		>
			Murot-SCA
		</a>

		{#each navItems as item (item.href)}
			<a
				href={item.href}
				class={item.active ? 'murot-nav-link active' : 'murot-nav-link'}
			>
				{item.label}
			</a>
		{/each}

		<div class="mt-auto flex flex-col gap-1 border-t border-murot-surface-muted p-3 text-[11px] text-murot-muted">
			<a
				href="/pairing"
				class="font-bold no-underline {(BotWhatsappState.isPaired() || UsersDataState.bs?.status === 'PAIRED') ? 'text-murot-primary hover:text-murot-primary' : 'text-murot-warn hover:text-murot-warn'}"
			>
				● {(BotWhatsappState.isPaired() || UsersDataState.bs?.status === 'PAIRED') ? 'Paired' : 'Unpaired'}
			</a>
			<span class="truncate" title={UsersDataState.u?.email ?? ''}>
				{UsersDataState.u?.display_name ?? UsersDataState.u?.email ?? ''}
			</span>
		</div>
	</nav>

	<main class="flex min-h-0 min-w-0 flex-1 flex-col {isFixedViewport ? 'overflow-hidden' : ''}">
		{@render children()}
	</main>
</div>
