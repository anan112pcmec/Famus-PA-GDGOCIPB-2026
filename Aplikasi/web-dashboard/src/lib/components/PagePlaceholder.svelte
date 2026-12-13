<script lang="ts">
	let { title, description = '' }: { title: string; description?: string } = $props();
</script>

<section class="p-8">
	<h1 class="text-2xl font-semibold">{title}</h1>
	{#if description}
		<p class="mt-1 text-slate-600">{description}</p>
	{/if}
	<div class="mt-6 rounded-lg border border-dashed border-slate-300 p-10 text-center text-sm text-slate-400">
		Belum diimplementasi
	</div>
</section>
