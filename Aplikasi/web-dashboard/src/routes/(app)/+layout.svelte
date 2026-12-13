<script lang="ts">
	import Sidebar from '#lib/components/Sidebar.svelte';
	let { children } = $props();
</script>

<!-- TODO: guard auth (redirect ke /login kalau belum login) lewat +layout.ts atau hooks.server.ts -->
<div class="flex min-h-screen">
	<Sidebar />
	<main class="flex-1">
		{@render children()}
	</main>
</div>
