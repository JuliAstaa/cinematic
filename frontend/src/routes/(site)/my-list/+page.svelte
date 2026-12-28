<script lang="ts">
	import X from '@lucide/svelte/icons/x';
	import Poster from '#lib/components/movie/Poster.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { watchlist } from '#lib/stores/watchlist.svelte.ts';
	import { ago, plural, runtime } from '#lib/utils/format.ts';
</script>

<svelte:head><title>My List · Cinémathèque</title></svelte:head>

<header class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-2 border-b border-ink pb-5">
	<h1 class="text-5xl font-black sm:text-6xl">My List</h1>
	{#if watchlist.entries.length}<p class="text-sm text-ink-soft">{plural(watchlist.entries.length, 'movie')} saved</p>{/if}
</header>

{#if watchlist.error}
	<div class="py-12"><LoadError error={watchlist.error} retry={() => watchlist.load()} /></div>
{:else if watchlist.entries.length}
	<ul class="grid gap-x-12 lg:grid-cols-2">
		{#each watchlist.entries as { id, movie, addedAt } (id)}
			<li class="flex gap-5 border-b border-ink/30 py-7">
				<a href="/movies/{movie.id}" tabindex="-1" aria-hidden="true" class="w-28 shrink-0 sm:w-36"><Poster {movie} /></a>
				<div class="flex min-w-0 flex-1 flex-col">
					<h2 class="text-2xl leading-tight font-bold"><a class="decoration-burgundy decoration-1 underline-offset-4 hover:underline" href="/movies/{movie.id}">{movie.title}</a></h2>
					<p class="numerals mt-1 text-sm text-ink-soft">{movie.director}, {movie.releaseYear} · {runtime(movie.runtime)}</p>
					<p class="mt-3 line-clamp-3 font-serif text-sm leading-relaxed">{movie.overview}</p>
					<div class="mt-auto flex flex-wrap items-center gap-x-4 gap-y-2 pt-4">
						<Button size="sm" variant="outline" href="/movies/{movie.id}">View details</Button>
						<Button size="sm" variant="quiet" aria-label="Remove {movie.title} from My List" disabled={watchlist.busy.has(movie.id)} onclick={() => watchlist.toggle(movie)}><X size={16} /> Remove</Button>
						<span class="text-sm text-ink-soft">Added {ago(addedAt)}</span>
					</div>
				</div>
			</li>
		{/each}
	</ul>
{:else if watchlist.loading}
	<p class="sr-only" role="status">Loading your list</p>
	<div class="grid gap-12 py-7 lg:grid-cols-2">{#each { length: 4 }, i (i)}<Skeleton class="h-52" />{/each}</div>
{:else}
	<div class="py-12">
		<Notice title="Nothing saved yet" message="Choose “Add to My List” on any movie and it will be kept here for you.">
			<Button href="/movies">Browse movies</Button>
		</Notice>
	</div>
{/if}
