<script lang="ts">
	import { goto } from '$app/navigation';
	import AdminHeading from '#lib/components/admin/AdminHeading.svelte';
	import MovieForm from '#lib/components/admin/MovieForm.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { createMovie, getCapabilities } from '#lib/services/admin.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { uploads } from '#lib/stores/uploads.svelte.ts';
	import type { MovieInput } from '#lib/types/index.ts';

	const server = resource(getCapabilities);

	async function save(input: MovieInput, file?: File) {
		const movie = await createMovie(input);
		if (file) uploads.add(movie, file);
		toasts.show(server.data?.uploads ? `Added ${movie.title}` : `Added ${movie.title}. Its file is queued for processing.`, {
			action: { label: 'Add subtitles', run: () => void goto(`/admin/movies/${movie.id}/edit#subtitles`) }
		});
		await goto('/admin/movies');
	}
</script>

<svelte:head><title>Add movie · Archive office</title></svelte:head>
<AdminHeading title="Add movie" />
{#if server.data}<MovieForm uploads={server.data.uploads} lookup={server.data.lookup} submitText="Add movie" onsave={save} />
{:else if server.error}<LoadError error={server.error} retry={server.reload} />
{:else}<Skeleton class="h-96" />{/if}
