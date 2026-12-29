<script lang="ts">
	import { onDestroy } from 'svelte';
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { cinema } from '#lib/stores/cinema.svelte.ts';
	import VideoPlayer from './VideoPlayer.svelte';

	/** Keeps one player alive across pages: large on its own page, or small in the corner of others. */
	const watching = $derived(page.route.id === '/watch/[id]' && page.params.id === cinema.movieId);

	afterNavigate(() => {
		if (!watching && !cinema.mini && page.route.id !== '/watch/[id]') cinema.close();
	});
	onDestroy(() => cinema.close()); // signed out

	function shrink() {
		cinema.mini = true;
		void goto(`/movies/${cinema.movieId}`);
	}
</script>

{#if cinema.playback && (watching || cinema.mini)}
	<section
		aria-label={watching ? 'Player' : 'Mini player'}
		class="fixed overflow-hidden {watching ? 'inset-0 z-40 phone:bottom-auto phone:aspect-video' : 'right-4 bottom-20 z-45 aspect-video w-64 border border-ink shadow-print lg:right-6 lg:bottom-6 lg:w-96'}"
	>
		{#key cinema.playback}
			<VideoPlayer playback={cinema.playback} mini={!watching} onretry={() => cinema.load()} onshrink={shrink} onexpand={() => goto(`/watch/${cinema.movieId}`)} onclose={() => cinema.close()} />
		{/key}
	</section>
{/if}
