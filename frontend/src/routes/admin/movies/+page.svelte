<script lang="ts">
	import Eye from '@lucide/svelte/icons/eye';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import AdminHeading from '#lib/components/admin/AdminHeading.svelte';
	import MediaStatusLabel from '#lib/components/admin/MediaStatusLabel.svelte';
	import Poster from '#lib/components/movie/Poster.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import ConfirmDialog from '#lib/components/ui/ConfirmDialog.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { deleteMovie, listAdminMovies } from '#lib/services/admin.ts';
	import { toApiError } from '#lib/services/api.ts';
	import { listGenres } from '#lib/services/movies.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { uploads } from '#lib/stores/uploads.svelte.ts';
	import { watchlist } from '#lib/stores/watchlist.svelte.ts';
	import type { MovieDetail, MovieSort } from '#lib/types/index.ts';
	import { date, fileSize, plural } from '#lib/utils/format.ts';

	let text = $state('');
	let q = $state('');
	let genre = $state('');
	let sort = $state<MovieSort>('added');
	let doomed = $state.raw<MovieDetail>();
	let deleting = $state(false);

	$effect(() => {
		const next = text.trim();
		const timer = setTimeout(() => (q = next), 250);
		return () => clearTimeout(timer);
	});
	const movies = resource(() => (void uploads.finished, listAdminMovies({ q, genre, sort })));
	const genres = resource(listGenres);
	const icon = 'grid size-10 place-items-center border border-transparent transition-colors hover:border-ink';

	async function remove() {
		if (!doomed) return;
		deleting = true;
		try {
			await deleteMovie(doomed.id);
			uploads.removeMovie(doomed.id);
			toasts.show(`Deleted ${doomed.title}`);
			void watchlist.load();
			genres.reload();
		} catch (e) {
			toasts.show(toApiError(e).message, { tone: 'error' });
		}
		movies.reload();
		deleting = false;
		doomed = undefined;
	}
</script>

<svelte:head><title>Movies · Archive office</title></svelte:head>

<AdminHeading title="Movies"><Button href="/admin/movies/new"><Plus size={18} /> Add movie</Button></AdminHeading>

<div role="search" class="grid gap-3 sm:grid-cols-[2fr_1fr_1fr]">
	<label><span class="mb-1 block text-sm">Search</span><input class="field" type="search" placeholder="Title, director or cast" bind:value={text} /></label>
	<label><span class="mb-1 block text-sm">Genre</span><select class="field" bind:value={genre}><option value="">All genres</option>{#each genres.data ?? [] as g (g.name)}<option>{g.name}</option>{/each}</select></label>
	<label><span class="mb-1 block text-sm">Sort by</span><select class="field" bind:value={sort}><option value="added">Recently added</option><option value="title">Title</option><option value="year">Release year</option><option value="popular">Most played</option></select></label>
</div>
<p role="status" class="py-4 text-sm text-ink-soft">{movies.data ? plural(movies.data.total, 'movie') : 'Loading movies'}</p>

{#if movies.error}
	<LoadError error={movies.error} retry={movies.reload} />
{:else if !movies.data}
	<Skeleton class="h-96" />
{:else if !movies.data.items.length}
	<Notice title={q || genre ? 'No matching movies' : 'The shelves are empty'} message={q || genre ? 'Try fewer words or another genre.' : 'Add the first movie to start the archive.'}>
		{#if q || genre}<Button onclick={() => { text = q = genre = ''; }}>Clear filters</Button>{:else}<Button href="/admin/movies/new">Add movie</Button>{/if}
	</Notice>
{:else}
	<table class="ledger" aria-busy={movies.loading}>
		<thead><tr><th>Movie</th><th>Director</th><th>Genres</th><th>File</th><th>Status</th><th>Added</th><th><span class="sr-only">Actions</span></th></tr></thead>
		<tbody>
			{#each movies.data.items as movie (movie.id)}
				<tr>
					<td class="lg:min-w-52"><div class="flex items-center gap-3"><Poster {movie} class="w-10 shrink-0" /><div><p class="font-display text-base leading-tight font-bold">{movie.title}</p><p class="numerals text-ink-soft">{movie.releaseYear}{movie.featured ? ' · Featured' : ''}</p></div></div></td>
					<td data-label="Director">{movie.director}</td>
					<td data-label="Genres">{movie.genres.join(', ')}</td>
					<td data-label="File" class="numerals whitespace-nowrap">{movie.media?.filename ? `${movie.media.format}, ${fileSize(movie.media.fileSize)}` : 'None'}</td>
					<td data-label="Status">{#if movie.media}<MediaStatusLabel status={movie.media.status} empty={!movie.media.storagePath} />{:else}None{/if}</td>
					<td data-label="Added" class="numerals">{date(movie.addedAt)}</td>
					<td>
						<div class="-ml-2.5 flex lg:ml-0 lg:justify-end">
							<a class={icon} href="/movies/{movie.id}" aria-label="View {movie.title}" title="View"><Eye size={18} /></a>
							<a class={icon} href="/admin/movies/{movie.id}/edit" aria-label="Edit {movie.title}" title="Edit"><Pencil size={18} /></a>
							<button class="{icon} text-burgundy-deep" aria-label="Delete {movie.title}" title="Delete" onclick={() => (doomed = movie)}><Trash2 size={18} /></button>
						</div>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
{/if}

{#if doomed}
	<ConfirmDialog title="Delete {doomed.title}?" message="The movie, its film file, and everyone’s saved progress for it will be removed. This cannot be undone." confirmText="Delete movie" busy={deleting} onconfirm={remove} oncancel={() => (doomed = undefined)} />
{/if}
