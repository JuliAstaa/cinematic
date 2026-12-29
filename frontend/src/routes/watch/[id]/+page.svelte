<script lang="ts">
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import Button from '#lib/components/ui/Button.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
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
	<p role="status" class="grid h-dvh place-items-center bg-night font-display text-2xl text-ivory">{cinema.playback ? '' : 'Threading the projector…'}</p>
{/if}
