<script lang="ts">
	import Play from '@lucide/svelte/icons/play';
	import Button from '#lib/components/ui/Button.svelte';
	import type { MovieDetail } from '#lib/types/index.ts';

	let { movie, resume = false }: { movie: MovieDetail; resume?: boolean } = $props();
</script>

{#if movie.media?.status === 'ready'}
	<Button href="/watch/{movie.id}"><Play size={18} fill="currentColor" /> {resume ? 'Resume' : 'Play'}</Button>
{:else}
	<Button disabled><Play size={18} /> {movie.media?.status === 'failed' ? 'File unavailable' : 'Not ready yet'}</Button>
{/if}
