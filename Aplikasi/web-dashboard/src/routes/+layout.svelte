<script lang="ts">
	import { page } from '$app/state';
	import { fade } from 'svelte/transition';
	import "./app.css"
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

{#key page.url.pathname}
	<div class="flex min-h-0 min-w-0 flex-1 flex-col" transition:fade={{ duration: 160 }}>
		{@render children()}
	</div>
{/key}
