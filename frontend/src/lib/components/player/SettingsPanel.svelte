<script lang="ts">
	import Minus from '@lucide/svelte/icons/minus';
	import Plus from '@lucide/svelte/icons/plus';
	import { SPEEDS, type PlayerController } from '#lib/player/controller.svelte.ts';
	import OptionGroup from './OptionGroup.svelte';
	import QualityOptions from './QualityOptions.svelte';
	let { player }: { player: PlayerController } = $props();
	const { playback, subtitles } = $derived(player);
	const timing = $derived(subtitles.offset === 0 ? 'As in the file' : `${Math.abs(subtitles.offset)} s ${subtitles.offset > 0 ? 'later' : 'earlier'}`);
	const step = 'grid size-10 place-items-center border border-ivory/40 transition-colors hover:bg-ivory/15 focus-visible:outline-mustard';
	const speeds = SPEEDS.map((s) => ({ id: String(s), label: s === 1 ? 'Normal' : `${s}×` }));
</script>

<div id="player-settings" class="absolute right-3 bottom-full mb-2 max-h-[min(36rem,calc(100dvh-11rem))] w-[min(36rem,calc(100vw-1.5rem))] overflow-y-auto border border-ivory/40 bg-night p-5 text-ivory shadow-print phone:fixed phone:inset-x-0 phone:top-[56.25vw] phone:bottom-0 phone:mb-0 phone:max-h-none phone:w-full phone:border-x-0 phone:border-b-0">
	<div class="grid gap-x-8 gap-y-6 sm:grid-cols-2">
		<div>
			<OptionGroup title="Subtitles" options={[{ id: 'off', label: 'Off' }, ...playback.subtitles]} value={subtitles.selected} onselect={(id) => void subtitles.select(id)} />
			{#if subtitles.error}<p role="alert" class="mt-2 text-sm">{subtitles.error}</p>{/if}
			{#if subtitles.track?.language}
				<div role="group" aria-label="Subtitle timing" class="mt-2 flex items-center gap-2 text-sm">
					<span class="mr-auto">Timing</span>
					<button class={step} aria-label="Show subtitles earlier" onclick={() => subtitles.shift(-0.5)}><Minus size={18} /></button>
					<span class="numerals min-w-20 text-center" role="status">{timing}</span>
					<button class={step} aria-label="Show subtitles later" onclick={() => subtitles.shift(0.5)}><Plus size={18} /></button>
				</div>
			{/if}
		</div>
		<OptionGroup title="Audio" options={playback.audioTracks} value={player.audio} onselect={(id) => (player.audio = id)} />
		<QualityOptions {player} />
		<OptionGroup title="Speed" options={speeds} value={String(player.speed)} onselect={(id) => player.setSpeed(Number(id))} />
	</div>
	{#if playback.source.type === 'demo'}
		<p class="mt-5 border-t border-ivory/30 pt-3 text-sm text-ivory/80">This is a demo reel with one picture and one soundtrack. Audio and quality can be chosen but do not change it, and only subtitles added to the film are real.</p>
	{/if}
</div>
