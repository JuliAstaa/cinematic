<script lang="ts">
	import { SPEEDS, type PlayerController } from '#lib/player/controller.svelte.ts';
	import OptionGroup from './OptionGroup.svelte';
	let { player }: { player: PlayerController } = $props();
	const { playback } = $derived(player);
	const speeds = SPEEDS.map((s) => ({ id: String(s), label: s === 1 ? 'Normal' : `${s}×` }));
</script>

<div id="player-settings" class="absolute right-3 bottom-full mb-2 max-h-[min(30rem,calc(100dvh-11rem))] w-[min(36rem,calc(100vw-1.5rem))] overflow-y-auto border border-ivory/40 bg-night p-5 text-ivory shadow-print">
	<div class="grid gap-x-8 gap-y-6 sm:grid-cols-2">
		<OptionGroup title="Subtitles" options={[{ id: 'off', label: 'Off' }, ...playback.subtitles]} value={player.subtitle} onselect={(id) => (player.subtitle = id)} />
		<OptionGroup title="Audio" options={playback.audioTracks} value={player.audio} onselect={(id) => (player.audio = id)} />
		<OptionGroup title="Quality" options={playback.qualities} value={player.quality} onselect={(id) => (player.quality = id)} />
		<OptionGroup title="Speed" options={speeds} value={String(player.speed)} onselect={(id) => player.setSpeed(Number(id))} />
	</div>
	{#if playback.source.type === 'demo'}
		<p class="mt-5 border-t border-ivory/30 pt-3 text-sm text-ivory/80">This is a demo reel with one picture and one soundtrack. Audio and quality can be chosen but do not change it, and subtitles are sample lines.</p>
	{/if}
</div>
