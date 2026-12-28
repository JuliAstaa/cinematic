<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import Poster from '#lib/components/movie/Poster.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { searchMetadata } from '#lib/services/admin.ts';
	import { toApiError } from '#lib/services/api.ts';
	import type { MetadataResult } from '#lib/types/index.ts';
	import { plural } from '#lib/utils/format.ts';

	let { real, onselect }: { /** Searches Wikipedia rather than sample results. */ real: boolean; onselect: (result: MetadataResult) => void } = $props();
	let q = $state('');
	let busy = $state(false);
	let error = $state('');
	let results = $state.raw<MetadataResult[]>();
	let filled = $state(''); // the film a chosen file was matched to

	const words = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/[^\p{L}\p{N}]+/gu, ' ').trim() + ' ';

	/**
	 * Looks up a title and returns the best match, leaving the others to choose from.
	 * Returns nothing when the best match has a different title, since it may be another film.
	 */
	export async function match(title: string) {
		q = title;
		await search();
		const best = results?.[0];
		const wanted = words(title);
		const undated = words(title.replace(/ \d{4}$/, ''));
		// Summaries open with the film's name, sometimes in another language than its title.
		if (!best || ![best.title, best.originalTitle, best.overview].some((t) => wanted.startsWith(words(t)) || words(t).startsWith(undated))) return;
		filled = `${best.title} (${best.releaseYear})`;
		return best;
	}

	async function search(event?: SubmitEvent) {
		event?.preventDefault();
		if (!q.trim() || busy) return;
		filled = '';
		busy = true;
		error = '';
		try {
			results = await searchMetadata(q);
		} catch (e) {
			error = toApiError(e).message;
			results = undefined;
		}
		busy = false;
	}
</script>

<section class="border border-ink bg-ivory p-5 sm:p-6">
	<h2 class="text-2xl font-bold">Look up on Wikipedia</h2>
	<p class="mt-1 text-sm text-ink-soft">{real ? 'Search by title, with the year if you know it. Choosing a video file below searches for you.' : 'With mock data this searches eight sample results, such as Rashomon or Ikiru.'}</p>
	<form onsubmit={search} class="mt-4 flex gap-3">
		<input class="field min-w-0 flex-1" type="search" aria-label="Movie title" placeholder={real ? 'Diary of a Wimpy Kid 2010' : 'Movie title or director'} bind:value={q} />
		<Button type="submit" variant="outline" disabled={busy}><Search size={18} /> {busy ? 'Searching…' : 'Search'}</Button>
	</form>
	<div role="status">
		{#if error}<p class="mt-4 font-medium text-burgundy-deep">{error}</p>
		{:else if filled}<p class="mt-4 font-medium">Filled in from {filled}.{results && results.length > 1 ? ' Not the right film? Choose another:' : ''}</p>
		{:else if results}<p class="mt-4 text-sm">{results.length ? plural(results.length, 'match', 'matches') : 'No match. Try another spelling, or fill in the form by hand.'}</p>{/if}
	</div>
	{#if results && results.length > (filled ? 1 : 0)}
		<ul class="mt-2">
			{#each results as r (r.externalId)}
				<li class="flex items-center gap-4 border-t border-ink/20 py-3">
					<Poster movie={r} class="w-12 shrink-0" />
					<div class="min-w-0 flex-1"><p class="font-display text-lg leading-tight font-bold">{r.title}</p><p class="text-sm text-ink-soft">{[r.director, r.releaseYear || ''].filter(Boolean).join(', ')}</p></div>
					<Button size="sm" aria-label="Use details for {r.title}" onclick={() => { onselect(r); results = undefined; filled = ''; }}>Use details</Button>
				</li>
			{/each}
		</ul>
	{/if}
</section>
