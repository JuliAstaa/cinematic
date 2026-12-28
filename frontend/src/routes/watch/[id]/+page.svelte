<script lang="ts">
	import { page } from '$app/state';
	import VideoPlayer from '#lib/components/player/VideoPlayer.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import { getPlayback } from '#lib/services/movies.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';

	const id = $derived(page.params.id ?? '');
	const playback = resource(() => getPlayback(id));
</script>

<svelte:head><title>{playback.data ? `Watching ${playback.data.movie.title}` : 'Player'} · Cinémathèque</title></svelte:head>

{#if playback.error?.code === 'media_not_ready'}
	<main class="page py-24">
		<Notice title="This film is not ready to screen" message="Its media file is still being prepared, or could not be processed." role="alert">
			<Button href="/movies/{id}">Back to the movie</Button>
		</Notice>
	</main>
{:else if playback.error}
	<main class="page py-24"><LoadError error={playback.error} retry={playback.reload} /></main>
{:else if playback.data && !playback.loading}
	<main>
		{#key playback.data}<VideoPlayer playback={playback.data} onretry={playback.reload} />{/key}
	</main>
{:else}
	<p role="status" class="grid h-dvh place-items-center bg-night font-display text-2xl text-ivory">Threading the projector…</p>
{/if}
