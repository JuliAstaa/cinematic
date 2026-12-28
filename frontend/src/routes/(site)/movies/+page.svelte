<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import MovieCard from '#lib/components/movie/MovieCard.svelte';
	import PosterGridSkeleton from '#lib/components/movie/PosterGridSkeleton.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import { listGenres, listMovies } from '#lib/services/movies.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import type { MovieSort } from '#lib/types/index.ts';
	import { plural } from '#lib/utils/format.ts';

	const PAGE = 24;
	const sorts: Record<MovieSort, string> = { added: 'Recently added', title: 'Title', year: 'Release year', popular: 'Most played' };

	// The address holds every filter, so searches can be bookmarked and Back works.
	const param = (name: string) => page.url.searchParams.get(name) ?? '';
	const q = $derived(param('q'));
	const genre = $derived(param('genre'));
	const year = $derived(/^\d{1,4}$/.test(param('year')) ? param('year') : '');
	const sort = $derived<MovieSort>(param('sort') in sorts ? (param('sort') as MovieSort) : 'added');
	const limit = $derived(Math.max(PAGE, Number.parseInt(param('show')) || PAGE));
	const filtered = $derived(Boolean(q || genre || year));

	const movies = resource(() => listMovies({ q, genre, year, sort, limit }));
	const genres = resource(listGenres);
	// An address may name a genre or year the archive lacks; keep it visible in its menu.
	const withCurrent = (options: string[], current: string) => (current && !options.includes(current) ? [current, ...options] : options);
	const genreNames = $derived(withCurrent(genres.data?.map((g) => g.name) ?? [], genre));
	const years = $derived(withCurrent(movies.data?.years.map(String) ?? [], year));

	function set(changes: Record<string, string>, replace = false) {
		const params = new URLSearchParams(page.url.search);
		if (!('show' in changes)) params.delete('show');
		for (const [key, value] of Object.entries(changes)) {
			if (value) params.set(key, value);
			else params.delete(key);
		}
		void goto(`/movies${params.size ? `?${params}` : ''}`, { replace, reset: false });
	}

	// The box runs ahead of the address while someone types, and follows it otherwise.
	let text = $derived(q);
	let timer: ReturnType<typeof setTimeout> | undefined;
	function type(value: string) {
		text = value;
		clearTimeout(timer);
		timer = setTimeout(() => {
			set({ q: value.trim() }, true);
		}, 250);
	}
	$effect(() => () => clearTimeout(timer));
	const grid = 'grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 sm:gap-x-6 md:grid-cols-4 lg:grid-cols-6';
</script>

<svelte:head><title>Movies · Cinémathèque</title></svelte:head>

<h1 class="text-5xl font-black sm:text-6xl">Movies</h1>

<div role="search" class="mt-6 grid grid-cols-2 gap-x-4 gap-y-3 border-y border-ink py-4 lg:grid-cols-[2fr_1fr_1fr_1fr]">
	<label class="relative col-span-2 lg:col-span-1">
		<span class="mb-1 block text-sm">Search</span>
		<input class="field pr-10" type="search" placeholder="Title, director or cast" value={text} oninput={(e) => type(e.currentTarget.value)} />
		<Search size={18} class="pointer-events-none absolute right-3 bottom-3 {q ? 'hidden' : ''}" aria-hidden="true" />
	</label>
	<label>
		<span class="mb-1 block text-sm">Genre</span>
		<select class="field" value={genre} onchange={(e) => set({ genre: e.currentTarget.value })}>
			<option value="">All genres</option>
			{#each genreNames as name (name)}<option>{name}</option>{/each}
		</select>
	</label>
	<label>
		<span class="mb-1 block text-sm">Release year</span>
		<select class="field" value={year} onchange={(e) => set({ year: e.currentTarget.value })}>
			<option value="">All years</option>
			{#each years as y (y)}<option>{y}</option>{/each}
		</select>
	</label>
	<label class="col-span-2 lg:col-span-1">
		<span class="mb-1 block text-sm">Sort by</span>
		<select class="field" value={sort} onchange={(e) => set({ sort: e.currentTarget.value === 'added' ? '' : e.currentTarget.value })}>
			{#each Object.entries(sorts) as [value, label] (value)}<option {value}>{label}</option>{/each}
		</select>
	</label>
</div>

<div class="flex min-h-14 items-center justify-between gap-4 text-sm text-ink-soft">
	<p role="status">{movies.data && !movies.error ? plural(movies.data.total, 'movie') : ''}</p>
	{#if filtered}<button class="link h-11 text-ink" onclick={() => set({ q: '', genre: '', year: '' })}>Clear filters</button>{/if}
</div>

{#if movies.error}
	<LoadError error={movies.error} retry={movies.reload} />
{:else if !movies.data}
	<div class={grid}><PosterGridSkeleton /></div>
{:else if movies.data.items.length === 0}
	{#if filtered}
		<Notice title="No matching movies" message="Nothing in the archive fits these filters. Try fewer words, or another genre or year.">
			<Button onclick={() => set({ q: '', genre: '', year: '' })}>Clear filters</Button>
		</Notice>
	{:else}
		<Notice title="The shelves are empty" message="Movies appear here once they are added from the admin pages." />
	{/if}
{:else}
	<div class="{grid} transition-opacity {movies.loading ? 'opacity-60' : ''}" aria-busy={movies.loading}>
		{#each movies.data.items as movie, i (movie.id)}<MovieCard {movie} eager={i < 6} />{/each}
	</div>
	{#if movies.data.items.length < movies.data.total}
		<div class="mt-12 text-center"><Button variant="outline" onclick={() => set({ show: String(limit + PAGE) }, true)}>Show more movies</Button></div>
	{/if}
{/if}
