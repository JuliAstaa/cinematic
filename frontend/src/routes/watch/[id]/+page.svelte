<script lang="ts">
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import Button from '#lib/components/ui/Button.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import { runtime } from '#lib/utils/format.ts';
	import { cinema } from '#lib/stores/cinema.svelte.ts';

	// The player itself lives in the root layout, so that it can outlast this page.
	const id = $derived(page.params.id ?? '');
	$effect(() => {
		const wanted = id;
		untrack(() => cinema.open(wanted));
	});
</script>

<svelte:head><title>{cinema.playback ? `Watching ${cinema.playback.movie.title}` : 'Player'} · Cinémathèque</title></svelte:head>

{#if cinema.error?.code === 'media_not_ready'}
	<main class="page py-24">
		<Notice title="This film is not ready to screen" message="Its media file is still being prepared, or could not be processed." role="alert">
			<Button href="/movies/{id}">Back to the movie</Button>
		</Notice>
	</main>
{:else if cinema.error}
	<main class="page py-24"><LoadError error={cinema.error} retry={() => cinema.load()} /></main>
{:else}
	{#if cinema.playback}
		{const movie = $derived(cinema.playback.movie)}
		<!-- Seen below the film on a phone held upright; elsewhere the player covers the page. -->
		<main class="page hidden pt-[calc(56.25vw+1.5rem)] pb-16 phone:block">
			<h1 class="text-3xl leading-tight font-black">{movie.title}</h1>
			<p class="numerals mt-2 text-ink-soft">{movie.releaseYear} · {runtime(movie.runtime)} · {movie.director}</p>
			<p class="mt-1 text-sm text-ink-soft">{movie.genres.join(', ')}</p>
			<p class="mt-5 border-t border-ink pt-5 font-serif leading-relaxed">{movie.overview}</p>
			<Button variant="outline" class="mt-6" href="/movies/{movie.id}">Back to the movie</Button>
		</main>
	{/if}
	<p role="status" class="grid h-dvh {cinema.playback ? 'phone:hidden' : ''} place-items-center bg-night font-display text-2xl text-ivory">{cinema.playback ? '' : 'Threading the projector…'}</p>
{/if}
