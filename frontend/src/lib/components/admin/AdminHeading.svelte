<script lang="ts">
	import type { Snippet } from 'svelte';
	let { title, children }: { title: string; children?: Snippet } = $props();
</script>

<header class="mb-7 flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-b border-ink pb-4">
	<h1 class="text-4xl font-black">{title}</h1>
	{@render children?.()}
</header>
