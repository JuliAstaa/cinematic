<script lang="ts">
	import LoaderCircle from '@lucide/svelte/icons/loader-circle';
	import Pause from '@lucide/svelte/icons/pause';
	import Play from '@lucide/svelte/icons/play';
	import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
	import RotateCw from '@lucide/svelte/icons/rotate-cw';
	import type { PlayerController } from '#lib/player/controller.svelte.ts';

	/** Large buttons in the middle of the picture, for touch screens only. */
	let { player, shown }: { player: PlayerController; shown: boolean } = $props();
	const control = 'grid place-items-center rounded-full bg-night/65 active:bg-night focus-visible:outline-mustard';
	const label = $derived(player.playing ? 'Pause' : player.ended ? 'Watch again' : 'Play');
</script>

<div class="pointer-events-none absolute inset-0 z-10 hidden items-center justify-center gap-8 transition-opacity pointer-coarse:flex {shown ? '*:pointer-events-auto' : 'opacity-0'}" inert={!shown}>
	<button class="{control} size-12" aria-label="Back 10 seconds" onclick={() => player.skip(-10)}><RotateCcw size={22} /></button>
	<button class="{control} size-16" aria-label={label} onclick={() => player.toggle()}>
		{#if player.waiting && player.playing}<LoaderCircle size={34} class="animate-spin" />{:else if player.playing}<Pause size={30} fill="currentColor" />{:else if player.ended}<RotateCcw size={28} />{:else}<Play size={30} fill="currentColor" />{/if}
	</button>
	<button class="{control} size-12" aria-label="Forward 10 seconds" onclick={() => player.skip(10)}><RotateCw size={22} /></button>
</div>
