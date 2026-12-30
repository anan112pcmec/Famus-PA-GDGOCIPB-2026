<script lang="ts">
	import "./app.css"
	import type { Snippet } from 'svelte';
	import { globalState } from '#lib/state/global.svelte.ts';

	let { children }: { children: Snippet } = $props();
</script>

{@render children()}

{#if globalState.toastMessage}
	<div class="murot-toast" role="status" data-toast="">
		{globalState.toastMessage}
	</div>
{/if}
