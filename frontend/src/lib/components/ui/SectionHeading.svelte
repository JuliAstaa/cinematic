<script lang="ts">
	import type { Snippet } from 'svelte';
	let { title, href, linkText, aside }: { title: string; href?: string; linkText?: string; aside?: Snippet } = $props();
</script>

<header class="rule-double mb-6">
	<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 pt-3">
		<h2 class="text-2xl font-bold sm:text-3xl">{title}</h2>
		{#if href}<a class="link text-sm" {href}>{linkText}</a>{/if}
		{@render aside?.()}
	</div>
</header>
