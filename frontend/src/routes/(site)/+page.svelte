<script lang="ts">
	import ContinueCard from '#lib/components/movie/ContinueCard.svelte';
	import FeaturedHero from '#lib/components/movie/FeaturedHero.svelte';
	import MovieCard from '#lib/components/movie/MovieCard.svelte';
	import Poster from '#lib/components/movie/Poster.svelte';
	import PosterGridSkeleton from '#lib/components/movie/PosterGridSkeleton.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import SectionHeading from '#lib/components/ui/SectionHeading.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { ApiError, toApiError } from '#lib/services/api.ts';
	import { clearProgress, getHistory } from '#lib/services/library.ts';
	import { getFeatured, listGenres, listMovies } from '#lib/services/movies.ts';
	import { session } from '#lib/stores/session.svelte.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import type { ProgressEntry } from '#lib/types/index.ts';
	import { ago, plural, runtime } from '#lib/utils/format.ts';

	const catalogue = resource(async () => {
		const [featured, recent, popular, genres] = await Promise.all([
			// An empty archive has nothing to feature; that is not a failure.
			getFeatured().catch((e) => {
				if (e instanceof ApiError && e.status === 404) return undefined;
				throw e;
			}),
			listMovies({ sort: 'added', limit: 6 }),
			listMovies({ sort: 'popular', limit: 5 }),
			listGenres()
		]);
		return { featured, recent: recent.items, popular: popular.items, genres };
	});
	const history = resource(getHistory);
	const unfinished = $derived(history.data?.filter((e) => !e.completed && e.currentPosition > 0).slice(0, 3) ?? []);
	const finished = $derived(history.data?.filter((e) => e.completed).slice(0, 5) ?? []);

	async function forget(entry: ProgressEntry) {
		try {
			await clearProgress(entry.movieId);
			history.data = history.data?.filter((e) => e.id !== entry.id);
		} catch (e) {
			toasts.show(toApiError(e).message, { tone: 'error' });
		}
	}
	const posterGrid = 'grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 sm:gap-x-6 lg:grid-cols-6';
</script>

<svelte:head><title>Cinémathèque, the vintage film archive</title></svelte:head>

{#if catalogue.data && !catalogue.data.recent.length}
	<div class="py-12">
		{#if session.user?.role === 'admin'}
			<Notice title="The archive is empty" message="Add your first movie and it will appear here."><Button href="/admin/movies/new">Add movie</Button></Notice>
		{:else}
			<Notice title="The archive is empty" message="No movies have been added yet. Come back soon." />
		{/if}
	</div>
{:else if catalogue.data}
	{const { featured, recent, popular, genres } = $derived(catalogue.data)}
	{#if featured}<FeaturedHero movie={featured} />{/if}

	<section class="mt-14">
		<SectionHeading title="Recently added" href="/movies" linkText="See all movies" />
		<div class={posterGrid}>
			{#each recent as movie (movie.id)}<MovieCard {movie} eager />{/each}
		</div>
	</section>

	{#if unfinished.length}
		<section class="mt-16">
			<SectionHeading title="Continue watching" />
			<div class="grid gap-x-6 gap-y-8 sm:grid-cols-2 lg:grid-cols-3">
				{#each unfinished as entry (entry.id)}<ContinueCard {entry} onremove={() => forget(entry)} />{/each}
			</div>
		</section>
	{/if}

	<div class="mt-16 grid gap-x-12 gap-y-16 lg:grid-cols-[3fr_2fr]">
		<section>
			<SectionHeading title="Popular movies" href="/movies?sort=popular" linkText="See the full ranking" />
			<ol>
				{#each popular as movie, i (movie.id)}
					<li class="border-b border-ink/30 first:-mt-2">
						<a href="/movies/{movie.id}" class="group flex items-center gap-4 py-3 sm:gap-6">
							<span class="numerals w-10 text-center font-display text-4xl font-black text-burgundy sm:w-14 sm:text-5xl">{i + 1}</span>
							<Poster {movie} class="w-14 shrink-0 sm:w-16" />
							<span class="min-w-0 flex-1">
								<span class="block font-display text-xl leading-tight font-bold decoration-burgundy decoration-1 underline-offset-4 group-hover:underline sm:text-2xl">{movie.title}</span>
								<span class="mt-1 block text-sm text-ink-soft">{movie.director}, {movie.releaseYear}</span>
							</span>
							<span class="numerals hidden text-sm text-ink-soft sm:block">{plural(movie.playCount, 'play')}</span>
						</a>
					</li>
				{/each}
			</ol>
		</section>

		<section>
			<SectionHeading title="Browse by genre" />
			<ul class="-mt-2">
				{#each genres as genre (genre.name)}
					<li>
						<a href="/movies?genre={encodeURIComponent(genre.name)}" class="flex min-h-11 items-baseline gap-2 py-2 font-serif text-lg transition-colors hover:text-burgundy" aria-label="{genre.name}, {plural(genre.count, 'movie')}">
							{genre.name}<span class="flex-1 border-b-2 border-dotted border-ink/40"></span><span class="numerals font-sans text-base">{genre.count}</span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	</div>

	{#if finished.length}
		<section class="mt-16">
			<SectionHeading title="Recently watched" />
			<ul class="-mt-2">
				{#each finished as { id, movie, lastWatchedAt } (id)}
					<li class="border-b border-ink/30">
						<a href="/movies/{movie.id}" class="group grid grid-cols-[1fr_auto] items-baseline gap-x-6 py-3 sm:grid-cols-[2fr_2fr_1fr_1fr]">
							<span class="font-display text-lg font-bold group-hover:underline">{movie.title}</span>
							<span class="hidden text-sm sm:block">{movie.director}</span>
							<span class="numerals hidden text-sm sm:block">{runtime(movie.runtime)}</span>
							<span class="text-right text-sm text-ink-soft">{ago(lastWatchedAt)}</span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
{:else if catalogue.error}
	<div class="py-12"><LoadError error={catalogue.error} retry={() => { catalogue.reload(); history.reload(); }} /></div>
{:else}
	<Skeleton class="aspect-16/10 sm:aspect-2/1" />
	<div class="mt-14 {posterGrid}"><PosterGridSkeleton count={6} /></div>
{/if}
