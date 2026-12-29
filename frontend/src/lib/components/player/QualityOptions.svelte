<script lang="ts">
	import type { PlayerController } from '#lib/player/controller.svelte.ts';
	import { RATES } from '#lib/player/quality.svelte.ts';
	import OptionGroup from './OptionGroup.svelte';

	let { player }: { player: PlayerController } = $props();
	const { playback, quality } = $derived(player);
	const megabits = (kbps: number) => `${kbps / 1000} Mbps`;
	const options = $derived(quality.adjustable ? [...playback.qualities, { id: 'custom', label: 'Custom' }] : playback.qualities);
	const field = 'h-10 w-full border border-ivory/40 bg-night px-2 text-sm text-ivory focus-visible:outline-mustard';
</script>

<div>
	<OptionGroup title="Quality" {options} value={quality.selected} onselect={(id) => player.setQuality(id)} />
	{#if quality.selected === 'custom'}
		<div class="mt-2 grid grid-cols-2 gap-3 text-sm">
			<label><span class="mb-1 block">Picture</span><select class={field} value={quality.height} onchange={(e) => player.setLimits(Number(e.currentTarget.value), quality.kbps)}>{#each quality.heights as h (h)}<option value={h}>{h}p</option>{/each}</select></label>
			<label><span class="mb-1 block">Data limit</span><select class={field} value={quality.kbps} onchange={(e) => player.setLimits(quality.height, Number(e.currentTarget.value))}>{#each RATES as r (r)}<option value={r}>{megabits(r)}</option>{/each}</select></label>
		</div>
	{/if}
	{#if quality.adjustable}
		<p class="numerals mt-2 text-sm text-ivory/80">{quality.gigabytesPerHour ? `Uses up to ${quality.gigabytesPerHour.toFixed(1)} GB an hour.` : 'The file as it was uploaded.'}</p>
	{/if}
</div>
