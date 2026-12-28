<script lang="ts">
	// Shows the poster, or a typeset one when a film has no artwork.
	import { assetUrl } from '#lib/services/api.ts';
	import type { Movie } from '#lib/types/index.ts';

	let { movie, eager = false, class: extra = '' }: { movie: Pick<Movie, 'title' | 'posterUrl' | 'releaseYear'> & { director?: string }; eager?: boolean; class?: string } = $props();
	let broken = $state('');
</script>

<div class="@container relative aspect-2/3 overflow-hidden bg-olive shadow-print {extra}">
	{#if movie.posterUrl && broken !== movie.posterUrl}
		<img src={assetUrl(movie.posterUrl)} alt="" width="600" height="900" loading={eager ? 'eager' : 'lazy'} decoding="async" onerror={() => (broken = movie.posterUrl)} class="size-full object-cover" />
	{:else}
		<div class="flex size-full flex-col justify-between border-[0.4em] border-[#efe3c8] bg-olive-deep p-[8cqw] text-center text-ivory" aria-hidden="true">
			<span class="line-clamp-5 font-display text-[13cqw] leading-tight font-bold break-words">{movie.title}</span>
			<span class="border-t border-ivory/50 pt-[3cqw] text-[7cqw]">{movie.releaseYear || ''}</span>
		</div>
	{/if}
</div>
