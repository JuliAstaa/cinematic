<script lang="ts">
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	let { count = 12 }: { count?: number } = $props();
</script>

<p class="sr-only" role="status">Loading movies</p>
{#each { length: count }, i (i)}
	<div>
		<Skeleton class="aspect-2/3" />
		<Skeleton class="mt-3 h-4 w-3/4" />
		<Skeleton class="mt-2 h-3 w-1/2" />
	</div>
{/each}
