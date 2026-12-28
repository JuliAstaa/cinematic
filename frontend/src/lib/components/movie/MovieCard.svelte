<script lang="ts">
	import type { Movie } from '#lib/types/index.ts';
	import { runtime } from '#lib/utils/format.ts';
	import Poster from './Poster.svelte';

	let { movie, eager = false }: { movie: Movie; eager?: boolean } = $props();
</script>

<a href="/movies/{movie.id}" class="group block">
	<Poster {movie} {eager} class="transition-transform duration-300 group-hover:-translate-y-1" />
	<h3 class="mt-3 text-[1.05rem] leading-snug font-bold decoration-burgundy decoration-1 underline-offset-4 group-hover:underline">{movie.title}</h3>
	<p class="numerals mt-0.5 text-sm text-ink-soft">{movie.releaseYear} · {runtime(movie.runtime)}</p>
</a>
