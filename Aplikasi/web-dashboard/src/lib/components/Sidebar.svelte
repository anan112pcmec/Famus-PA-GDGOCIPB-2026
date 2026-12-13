<script lang="ts">
	import { page } from '$app/state';
	import { navItems } from '#lib/nav.ts';
</script>

<aside class="flex w-56 shrink-0 flex-col border-r border-slate-200 bg-white">
	<div class="px-4 py-5 text-lg font-semibold">Famus-PA</div>
	<nav class="flex flex-col gap-1 px-2">
		{#each navItems as item}
			{@const active = item.href === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(item.href)}
			<a
				href={item.href}
				class="rounded-md px-3 py-2 text-sm hover:bg-slate-100 {active
					? 'bg-slate-100 font-medium'
					: 'text-slate-600'}"
			>
				{item.label}
			</a>
		{/each}
	</nav>
</aside>
