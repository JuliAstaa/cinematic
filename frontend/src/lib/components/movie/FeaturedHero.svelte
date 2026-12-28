<script lang="ts">
	import Button from '#lib/components/ui/Button.svelte';
	import type { MovieDetail } from '#lib/types/index.ts';
	import { runtime } from '#lib/utils/format.ts';
	import Backdrop from './Backdrop.svelte';
	import PlayButton from './PlayButton.svelte';

	let { movie }: { movie: MovieDetail } = $props();
</script>

<article class="relative lg:pb-14">
	<Backdrop {movie} eager class="aspect-16/10 sm:aspect-2/1 [&>img]:object-[60%_40%]" />
	<!-- The story card overlaps the plate, like a caption pasted onto a magazine spread. -->
	<div class="relative mx-3 -mt-12 border border-ink bg-ivory p-5 shadow-print sm:mx-8 sm:p-8 lg:absolute lg:bottom-0 lg:left-0 lg:m-0 lg:ml-8 lg:w-[27.5rem]">
		<p class="text-sm font-medium text-burgundy">Featured movie</p>
		<h1 class="mt-1 text-4xl leading-[1.05] font-black sm:text-5xl"><a href="/movies/{movie.id}">{movie.title}</a></h1>
		<p class="numerals mt-3 border-y border-ink/30 py-2 text-sm">{movie.releaseYear} · {movie.genres.join(', ')} · {runtime(movie.runtime)}</p>
		<p class="mt-4 line-clamp-5 font-serif text-[0.92rem] leading-relaxed">{movie.overview}</p>
		<div class="mt-6 flex flex-wrap gap-3">
			<PlayButton {movie} />
			<Button variant="outline" href="/movies/{movie.id}">More information</Button>
		</div>
	</div>
</article>
