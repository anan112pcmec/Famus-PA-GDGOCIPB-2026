<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';

	let { children }: { children: Snippet } = $props();

	const headerMode = $derived.by(() => {
		const path = page.url.pathname.replace(/\/+$/, '') || '/';
		if (path === '/') return 'home' as const;
		if (path === '/kebijakan-batasan') return 'policy' as const;
		return 'auth' as const;
	});
</script>

<div class="flex min-h-screen w-full flex-col bg-murot-bg font-sans text-murot-ink">
	<header class="flex flex-wrap items-center justify-between gap-2 border-b border-murot-border bg-white px-12 py-5">
		<a href="/" class="font-bold text-murot-ink no-underline hover:text-murot-ink">Murot-SCA</a>

		{#if headerMode === 'home'}
			<div class="flex flex-wrap items-center justify-between gap-2">
				<a href="/masuk" class="murot-btn murot-btn-secondary">Masuk</a>
				<a href="/kebijakan-batasan" class="murot-btn murot-btn-primary">Daftar</a>
			</div>
		{:else if headerMode === 'policy'}
			<div class="flex items-center gap-2">
				<a href="/masuk" class="murot-btn murot-btn-secondary">Masuk</a>
			</div>
		{:else}
			<div class="flex flex-wrap items-center justify-between gap-2"></div>
		{/if}
	</header>

	{@render children()}
</div>
