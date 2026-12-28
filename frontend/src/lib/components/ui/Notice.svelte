<script lang="ts">
	// One layout for empty, error and "not allowed" states.
	import type { Snippet } from 'svelte';
	let { title, message, role, children }: { title: string; message: string; role?: 'alert' | 'status'; children?: Snippet } = $props();
</script>

<div {role} class="mx-auto max-w-xl border-y border-ink/60 px-4 py-12 text-center">
	<h2 class="text-3xl font-bold">{title}</h2>
	<p class="mt-3 font-serif text-[0.95rem] leading-relaxed text-ink-soft">{message}</p>
	{#if children}<div class="mt-6 flex flex-wrap justify-center gap-3">{@render children()}</div>{/if}
</div>
