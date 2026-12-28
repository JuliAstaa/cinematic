<script lang="ts">
	import Star from '@lucide/svelte/icons/star';
	import { page } from '$app/state';
	import MediaStatusLabel from '#lib/components/admin/MediaStatusLabel.svelte';
	import Backdrop from '#lib/components/movie/Backdrop.svelte';
	import MovieCard from '#lib/components/movie/MovieCard.svelte';
	import PlayButton from '#lib/components/movie/PlayButton.svelte';
	import Poster from '#lib/components/movie/Poster.svelte';
	import WatchlistButton from '#lib/components/movie/WatchlistButton.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import ProgressRule from '#lib/components/ui/ProgressRule.svelte';
	import SectionHeading from '#lib/components/ui/SectionHeading.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { getHistory } from '#lib/services/library.ts';
	import { getMovie, listMovies } from '#lib/services/movies.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import type { Movie } from '#lib/types/index.ts';
	import { fileSize, runtime, timecode } from '#lib/utils/format.ts';

	const id = $derived(page.params.id ?? '');
	const film = resource(() => getMovie(id));
	const history = resource(getHistory);
	const movie = $derived(film.data?.id === id ? film.data : undefined);
	const progress = $derived(history.data?.find((e) => e.movieId === id && !e.completed && e.currentPosition > 0));
	const related = resource(async () => {
		if (!movie) return [];
		const { id: current, genres } = movie;
		const pages = await Promise.all(genres.map((genre) => listMovies({ genre, sort: 'popular', limit: 7 })));
		const found = new Map(pages.flatMap((p) => p.items).map((m) => [m.id, m]));
		found.delete(current);
		// Films sharing the most genres come first; ties keep their popularity order.
		const shared = (m: Movie) => m.genres.filter((g) => genres.includes(g)).length;
		return [...found.values()].sort((a, b) => shared(b) - shared(a) || b.playCount - a.playCount).slice(0, 6);
	});
</script>

<svelte:head><title>{movie ? `${movie.title} (${movie.releaseYear})` : 'Movie'} · Cinémathèque</title></svelte:head>

{#if film.error}
	<div class="py-12"><LoadError error={film.error} retry={film.reload} /></div>
{:else if !movie}
	<p class="sr-only" role="status">Loading movie</p>
	<Skeleton class="aspect-16/9 sm:aspect-[5/2]" />
	<Skeleton class="mt-8 h-14 w-2/3" />
	<Skeleton class="mt-4 h-40" />
{:else}
	<article>
		<Backdrop {movie} eager class="aspect-16/9 sm:aspect-[5/2] [&>img]:object-[50%_45%]" />
		<div class="grid gap-x-10 md:grid-cols-[13rem_1fr] lg:grid-cols-[18rem_1fr]">
			<div class="relative z-10 -mt-20 ml-4 w-32 sm:w-40 md:-mt-32 md:ml-6 md:w-auto">
				<Poster {movie} eager />
			</div>
			<header class="pt-5 md:pt-7">
				<h1 class="text-4xl leading-[1.05] font-black sm:text-6xl">{movie.title}</h1>
				{#if movie.originalTitle !== movie.title}<p class="mt-2 font-serif text-lg italic">{movie.originalTitle}</p>{/if}
				<p class="numerals mt-4 flex flex-wrap items-center gap-x-3 gap-y-1">
					<span>{movie.releaseYear}</span><span aria-hidden="true">·</span><span>{runtime(movie.runtime)}</span>
					{#if movie.rating}<span aria-hidden="true">·</span><span class="inline-flex items-center gap-1.5"><Star size={16} class="text-burgundy" fill="currentColor" aria-hidden="true" /><span class="sr-only">Rating</span>{movie.rating.toFixed(1)} out of 10</span>{/if}
				</p>
				<div class="mt-6 flex flex-wrap gap-3">
					<PlayButton {movie} resume={Boolean(progress)} />
					<WatchlistButton {movie} />
				</div>
				{#if progress}
					<div class="mt-5 max-w-sm">
						<ProgressRule value={progress.currentPosition} max={progress.duration} label="Watched" />
						<p class="numerals mt-1.5 text-sm text-ink-soft">Stopped at {timecode(progress.currentPosition)} of {timecode(progress.duration)}</p>
					</div>
				{/if}
			</header>
		</div>

		<div class="mt-12 grid gap-x-12 gap-y-12 lg:grid-cols-[3fr_2fr]">
			<section>
				<SectionHeading title="Overview" />
				<p class="max-w-prose font-serif text-lg leading-[1.8] first-letter:float-left first-letter:mt-1.5 first-letter:mr-3 first-letter:font-display first-letter:text-7xl first-letter:leading-[0.8] first-letter:font-black first-letter:text-burgundy">{movie.overview}</p>
			</section>
			<section>
				<SectionHeading title="Credits" />
				<dl class="grid grid-cols-[6rem_1fr] gap-y-3">
					<dt class="text-ink-soft">Director</dt><dd class="font-medium">{movie.director}</dd>
					{#if movie.cast.length}<dt class="text-ink-soft">Cast</dt><dd><ul>{#each movie.cast as name (name)}<li>{name}</li>{/each}</ul></dd>{/if}
					<dt class="text-ink-soft">Genre</dt>
					<dd class="flex flex-wrap gap-x-4 gap-y-1">{#each movie.genres as g (g)}<a class="link" href="/movies?genre={encodeURIComponent(g)}">{g}</a>{/each}</dd>
				</dl>
			</section>
		</div>

		{#if movie.media}
			{const m = $derived(movie.media)}
			<section class="mt-14">
				<SectionHeading title="Available media" />
				<dl class="grid grid-cols-2 gap-x-6 gap-y-5 sm:grid-cols-3 lg:grid-cols-6">
					{#each [['Format', m.format], ['Resolution', m.resolution], ['Video', m.videoCodec], ['Audio', m.audioCodec], ['File size', m.fileSize ? fileSize(m.fileSize) : '']].filter(([, v]) => v || m.status !== 'ready').map(([t, v]) => [t, v || 'Pending']) as [term, value] (term)}
						<div><dt class="text-sm text-ink-soft">{term}</dt><dd class="numerals mt-0.5 font-medium">{value}</dd></div>
					{/each}
					<div><dt class="text-sm text-ink-soft">Status</dt><dd class="mt-0.5"><MediaStatusLabel status={m.status} /></dd></div>
				</dl>
			</section>
		{/if}
	</article>

	{#if related.data?.length}
		<section class="mt-16">
			<SectionHeading title="You may also like" />
			<div class="grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 sm:gap-x-6 lg:grid-cols-6">
				{#each related.data as other (other.id)}<MovieCard movie={other} />{/each}
			</div>
		</section>
	{/if}
{/if}
