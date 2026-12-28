<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import Poster from '#lib/components/movie/Poster.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { searchMetadata } from '#lib/services/admin.ts';
	import { toApiError } from '#lib/services/api.ts';
	import type { MetadataResult } from '#lib/types/index.ts';
	import { plural } from '#lib/utils/format.ts';

	let { onselect }: { onselect: (result: MetadataResult) => void } = $props();
	let q = $state('');
	let busy = $state(false);
	let error = $state('');
	let results = $state.raw<MetadataResult[]>();

	async function search(event: SubmitEvent) {
		event.preventDefault();
		if (!q.trim()) return;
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
	<h2 class="text-2xl font-bold">Look up on TMDB</h2>
	<p class="mt-1 text-sm text-ink-soft">Fill the form from a match. This edition searches eight sample results, such as Rashomon, Ikiru or anything by Hitchcock.</p>
	<form onsubmit={search} class="mt-4 flex gap-3">
		<input class="field min-w-0 flex-1" type="search" aria-label="Movie title or director" placeholder="Movie title or director" bind:value={q} />
		<Button type="submit" variant="outline" disabled={busy}><Search size={18} /> {busy ? 'Searching…' : 'Search'}</Button>
	</form>
	<div role="status">
		{#if error}<p class="mt-4 font-medium text-burgundy-deep">{error}</p>
		{:else if results}<p class="mt-4 text-sm">{results.length ? plural(results.length, 'match', 'matches') : 'No match in the sample results. You can still fill in the form by hand.'}</p>{/if}
	</div>
	{#if results?.length}
		<ul class="mt-2">
			{#each results as r (r.externalId)}
				<li class="flex items-center gap-4 border-t border-ink/20 py-3">
					<Poster movie={r} class="w-12 shrink-0" />
					<div class="min-w-0 flex-1"><p class="font-display text-lg leading-tight font-bold">{r.title}</p><p class="text-sm text-ink-soft">{r.director}, {r.releaseYear}</p></div>
					<Button size="sm" aria-label="Use details for {r.title}" onclick={() => { onselect(r); results = undefined; }}>Use details</Button>
				</li>
			{/each}
		</ul>
	{/if}
</section>
