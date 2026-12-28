<script lang="ts">
	import { assetUrl } from '#lib/services/api.ts';
	import type { Movie } from '#lib/types/index.ts';

	let { movie, eager = false, class: extra = '' }: { movie: Pick<Movie, 'backdropUrl'>; eager?: boolean; class?: string } = $props();
	let broken = $state('');
</script>

<div class="overflow-hidden bg-olive-deep {extra}">
	{#if movie.backdropUrl && broken !== movie.backdropUrl}
		<img src={assetUrl(movie.backdropUrl)} alt="" width="1600" height="900" loading={eager ? 'eager' : 'lazy'} decoding="async" onerror={() => (broken = movie.backdropUrl)} class="size-full object-cover" />
	{/if}
</div>
