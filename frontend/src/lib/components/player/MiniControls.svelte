<script lang="ts">
	import Maximize2 from '@lucide/svelte/icons/maximize-2';
	import Pause from '@lucide/svelte/icons/pause';
	import Play from '@lucide/svelte/icons/play';
	import X from '@lucide/svelte/icons/x';
	import type { PlayerController } from '#lib/player/controller.svelte.ts';

	let { player, shown, onexpand, onclose }: { player: PlayerController; shown: boolean; onexpand: () => void; onclose: () => void } = $props();
	const control = 'grid size-11 shrink-0 place-items-center transition-colors hover:bg-ivory/15 focus-visible:-outline-offset-2 focus-visible:outline-mustard';
</script>

<div class="absolute inset-0 z-30 flex flex-col justify-between transition-opacity {shown ? '' : 'pointer-events-none opacity-0 focus-within:pointer-events-auto focus-within:opacity-100'}">
	<div class="flex items-center bg-linear-to-b from-night/90 to-transparent pb-3">
		<p class="min-w-0 flex-1 truncate pl-3 font-display font-bold">{player.playback.movie.title}</p>
		<button class={control} aria-label="Back to full player" title="Back to full player" onclick={onexpand}><Maximize2 size={18} /></button>
		<button class={control} aria-label="Close mini player" title="Close" onclick={onclose}><X size={20} /></button>
	</div>
	<button class="grid size-14 place-items-center self-center bg-night/70 transition-colors hover:bg-night focus-visible:outline-mustard" aria-label={player.playing ? 'Pause' : 'Play'} onclick={() => player.toggle()}>
		{#if player.playing}<Pause size={24} fill="currentColor" />{:else}<Play size={24} fill="currentColor" />{/if}
	</button>
	<div class="h-11 bg-linear-to-t from-night/70 to-transparent"></div>
</div>
<div class="pointer-events-none absolute inset-x-0 bottom-0 z-30 h-1 bg-ivory/35" aria-hidden="true"><div class="h-full bg-mustard" style:width="{(player.position / player.duration) * 100}%"></div></div>
