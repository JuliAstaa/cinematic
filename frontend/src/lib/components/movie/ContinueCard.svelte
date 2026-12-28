<script lang="ts">
	import Play from '@lucide/svelte/icons/play';
	import X from '@lucide/svelte/icons/x';
	import ProgressRule from '#lib/components/ui/ProgressRule.svelte';
	import type { ProgressEntry } from '#lib/types/index.ts';
	import { runtime } from '#lib/utils/format.ts';
	import Backdrop from './Backdrop.svelte';

	let { entry, onremove }: { entry: ProgressEntry; onremove: () => void } = $props();
	const left = $derived(Math.max(1, Math.round((entry.duration - entry.currentPosition) / 60)));
</script>

<article class="relative">
	<a href="/watch/{entry.movieId}" class="group block" aria-label="Resume {entry.movie.title}, {runtime(left)} left">
		<div class="relative">
			<Backdrop movie={entry.movie} class="aspect-video" />
			<span class="absolute bottom-3 left-3 grid size-11 place-items-center bg-ivory text-ink transition-colors group-hover:bg-burgundy group-hover:text-ivory"><Play size={18} fill="currentColor" /></span>
		</div>
		<ProgressRule value={entry.currentPosition} max={entry.duration} label="Watched" />
		<h3 class="mt-3 text-lg leading-snug font-bold">{entry.movie.title}</h3>
		<p class="numerals text-sm text-ink-soft">{runtime(left)} left</p>
	</a>
	<button class="absolute top-2 right-2 grid size-10 place-items-center bg-ink/80 text-ivory transition-colors hover:bg-ink" aria-label="Remove {entry.movie.title} from Continue Watching" onclick={onremove}><X size={16} /></button>
</article>
