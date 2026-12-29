<script lang="ts">
	import Play from '@lucide/svelte/icons/play';
	import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
	import Button from '#lib/components/ui/Button.svelte';
	import ProgressRule from '#lib/components/ui/ProgressRule.svelte';
	import type { Playback } from '#lib/types/index.ts';
	import { timecode } from '#lib/utils/format.ts';

	let { playback, onresume, onrestart }: { playback: Playback; onresume: () => void; onrestart: () => void } = $props();
</script>

<div class="absolute inset-0 phone:fixed z-20 grid place-items-center overflow-y-auto bg-night/75 p-4">
	<section aria-labelledby="resume-title" class="w-full max-w-md border border-ink bg-ivory p-6 text-ink shadow-print sm:p-8">
		<h2 id="resume-title" class="text-3xl leading-tight font-black">Pick up where you left off?</h2>
		<p class="numerals mt-3">You stopped {playback.movie.title} at {timecode(playback.resumePosition)} of {timecode(playback.duration)}.</p>
		<div class="mt-4"><ProgressRule value={playback.resumePosition} max={playback.duration} label="Watched" /></div>
		<div class="mt-7 flex flex-wrap gap-3">
			<Button onclick={onresume}><Play size={18} fill="currentColor" /> Resume</Button>
			<Button variant="outline" onclick={onrestart}><RotateCcw size={18} /> Start over</Button>
		</div>
	</section>
</div>
