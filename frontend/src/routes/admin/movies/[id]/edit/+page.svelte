<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import AdminHeading from '#lib/components/admin/AdminHeading.svelte';
	import SubtitleManager from '#lib/components/admin/SubtitleManager.svelte';
	import MovieForm from '#lib/components/admin/MovieForm.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { getCapabilities, updateMovie } from '#lib/services/admin.ts';
	import { getMovie } from '#lib/services/movies.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { uploads } from '#lib/stores/uploads.svelte.ts';
	import { watchlist } from '#lib/stores/watchlist.svelte.ts';
	import type { MovieInput } from '#lib/types/index.ts';

	const id = $derived(page.params.id ?? '');
	const movie = resource(() => getMovie(id));
	const server = resource(getCapabilities);

	async function save(input: MovieInput, file?: File) {
		const saved = await updateMovie(id, input);
		if (file) uploads.add(saved, file);
		void watchlist.load();
		toasts.show(`Saved ${saved.title}`);
		await goto('/admin/movies');
	}
</script>

<svelte:head><title>Edit {movie.data?.title ?? 'movie'} · Archive office</title></svelte:head>
<AdminHeading title={movie.data ? `Edit ${movie.data.title}` : 'Edit movie'}>
	{#if movie.data}<a class="link mr-5" href="#subtitles">Subtitles</a><a class="link" href="/movies/{id}">View movie page</a>{/if}
</AdminHeading>
{#if movie.error}<LoadError error={movie.error} retry={movie.reload} />
{:else if server.error}<LoadError error={server.error} retry={server.reload} />
{:else if movie.data?.id === id && server.data}{#key id}<MovieForm movie={movie.data} uploads={server.data.uploads} submitText="Save changes" onsave={save} /><SubtitleManager movieId={id} online={server.data.lookup} />{/key}
{:else}<Skeleton class="h-96" />{/if}
