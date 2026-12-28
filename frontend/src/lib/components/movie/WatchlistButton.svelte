<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Plus from '@lucide/svelte/icons/plus';
	import Button from '#lib/components/ui/Button.svelte';
	import { watchlist } from '#lib/stores/watchlist.svelte.ts';
	import type { Movie } from '#lib/types/index.ts';

	let { movie }: { movie: Movie } = $props();
	const saved = $derived(watchlist.has(movie.id));
</script>

<Button variant="outline" aria-pressed={saved} disabled={watchlist.busy.has(movie.id)} onclick={() => watchlist.toggle(movie)}>
	{#if saved}<Check size={18} /> In My List{:else}<Plus size={18} /> Add to My List{/if}
</Button>
