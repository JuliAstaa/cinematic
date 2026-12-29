<script lang="ts">
	import { onDestroy, untrack, type Snippet } from 'svelte';
	import type { PlayerController } from '#lib/player/controller.svelte.ts';
	import { FramePreview } from '#lib/player/preview.svelte.ts';
	import { timecode } from '#lib/utils/format.ts';

	/** Wraps the timeline and shows the film's picture at the point under the mouse. */
	let { player, disabled = false, children }: { player: PlayerController; disabled?: boolean; children: Snippet } = $props();

	const THUMB = 10; // px, the width of the timeline's handle
	const preview = untrack(() => new FramePreview(player.playback));
	onDestroy(() => preview.destroy());

	let width = $state(0);
	let x = $state<number>(); // where the mouse is, in px, or nothing when it is elsewhere
	const time = $derived(x === undefined ? 0 : Math.min(1, Math.max(0, (x - THUMB / 2) / (width - THUMB))) * player.duration);
	const current = $derived(preview.frame?.at === FramePreview.snap(time));

	function move(event: PointerEvent & { currentTarget: HTMLElement }) {
		// A finger covers the picture, and dragging already moves the film itself.
		if (event.pointerType === 'touch' || disabled) return;
		x = event.clientX - event.currentTarget.getBoundingClientRect().left;
		preview.show(time);
	}
	function leave() {
		x = undefined;
		preview.hide();
	}
	const draw = (image: HTMLCanvasElement) => (canvas: HTMLCanvasElement) => {
		canvas.width = image.width;
		canvas.height = image.height;
		canvas.getContext('2d')?.drawImage(image, 0, 0);
	};
</script>

<!-- The timeline inside stays the real control; this only follows the mouse. -->
<div class="relative" role="presentation" bind:clientWidth={width} onpointermove={move} onpointerleave={leave}>
	{#if x !== undefined && !disabled}
		<div class="pointer-events-none absolute bottom-full z-10 mb-1 -translate-x-1/2 border border-ivory/60 bg-night text-center shadow-print {preview.failed ? 'w-20' : 'w-40 sm:w-60'}" style:left="clamp({preview.failed ? '2.5rem' : 'var(--half)'}, {x}px, calc(100% - {preview.failed ? '2.5rem' : 'var(--half)'}))" aria-hidden="true" data-preview={current ? 'ready' : 'loading'}>
			{#if !preview.failed}
				{#if preview.frame}<canvas class="block w-full transition-opacity {current ? '' : 'opacity-35'}" {@attach draw(preview.frame.image)}></canvas>{:else}<div class="aspect-video"></div>{/if}
			{/if}
			<p class="numerals py-1 text-sm font-medium">{timecode(time)}</p>
		</div>
	{/if}
	{@render children()}
</div>

<style>
	div {
		--half: 5rem;
	}
	@media (width >= 40rem) {
		div {
			--half: 7.5rem;
		}
	}
</style>
