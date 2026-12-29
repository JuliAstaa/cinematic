<script lang="ts">
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import Captions from '@lucide/svelte/icons/captions';
	import CaptionsOff from '@lucide/svelte/icons/captions-off';
	import LoaderCircle from '@lucide/svelte/icons/loader-circle';
	import Minimize2 from '@lucide/svelte/icons/minimize-2';
	import Maximize from '@lucide/svelte/icons/maximize';
	import Minimize from '@lucide/svelte/icons/minimize';
	import Pause from '@lucide/svelte/icons/pause';
	import Play from '@lucide/svelte/icons/play';
	import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
	import RotateCw from '@lucide/svelte/icons/rotate-cw';
	import Settings from '@lucide/svelte/icons/settings';
	import Volume2 from '@lucide/svelte/icons/volume-2';
	import VolumeX from '@lucide/svelte/icons/volume-x';
	import { onMount, untrack } from 'svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { PlayerController } from '#lib/player/controller.svelte.ts';
	import type { Playback } from '#lib/types/index.ts';
	import { timecode } from '#lib/utils/format.ts';
	import MiniControls from './MiniControls.svelte';
	import ResumePrompt from './ResumePrompt.svelte';
	import SeekPreview from './SeekPreview.svelte';
	import SettingsPanel from './SettingsPanel.svelte';
	import TouchControls from './TouchControls.svelte';

	let { playback, mini = false, onretry, onshrink, onexpand, onclose }: {
		playback: Playback;
		/** Small, in the corner of another page. */
		mini?: boolean;
		onretry: () => void;
		onshrink: () => void;
		onexpand: () => void;
		onclose: () => void;
	} = $props();

	// The page mounts a fresh player for each playback, so the first value is the only one.
	const player = untrack(() => new PlayerController(playback));
	let choosing = $state(untrack(() => playback.resumePosition > 0));
	let settings = $state(false);
	let fullscreen = $state(false);
	let leftFullscreen = 0; // when, in ms
	let active = $state(true);
	let frame: HTMLElement;
	let video: HTMLVideoElement;
	let idle: ReturnType<typeof setTimeout>;
	let touch = false; // whether the last press was a finger

	const cue = $derived(player.subtitles.at(player.position));
	const showControls = $derived(active || !player.playing || settings);
	// Offered when the browser cannot play the file as uploaded.
	const easier = $derived(player.quality.adjustable && !player.quality.version ? (playback.qualities.find((q) => q.id.startsWith('720-')) ?? playback.qualities[1]) : undefined);
	const back = $derived(`/movies/${playback.movie.id}`);
	const control = 'grid size-11 shrink-0 place-items-center transition-colors hover:bg-ivory/15 focus-visible:outline-mustard disabled:opacity-40';

	function wake() {
		active = true;
		clearTimeout(idle);
		idle = setTimeout(() => (active = false), 3000);
	}
	function begin(from: number) {
		if (from !== player.position) player.seek(from);
		choosing = false;
		void player.play();
		wake();
	}
	function toggleFullscreen() {
		if (document.fullscreenElement) void document.exitFullscreen();
		else if (frame.requestFullscreen) void frame.requestFullscreen().then(turn, () => {});
		// iPhones only allow the video element itself to go full screen.
		else (video as HTMLVideoElement & { webkitEnterFullscreen?: () => void }).webkitEnterFullscreen?.();
	}

	/** Turns a phone's screen sideways for a wide film. Leaving full screen turns it back. */
	function turn() {
		if (!matchMedia('(pointer: coarse)').matches || video.videoHeight > video.videoWidth) return;
		const orientation = screen.orientation as ScreenOrientation & { lock?: (to: string) => Promise<void> };
		orientation.lock?.('landscape').catch(() => {}); // not every phone allows it
	}

	// A control clicked with the mouse would keep the keyboard, so Space would press it
	// again instead of pausing. Controls reached with Tab keep it.
	function releaseKeys(event: MouseEvent) {
		if (event.detail === 0) return; // pressed with a key
		setTimeout(() => {
			const focused = document.activeElement;
			if (focused instanceof HTMLElement && frame?.contains(focused) && focused.matches('button, input[type=range], input[type=radio]')) focused.blur();
		});
	}

	function shrink() {
		settings = false;
		onshrink();
	}

	function tapVideo() {
		if (mini) wake();
		else if (settings) settings = false;
		// A tap shows or hides the controls; pausing has its own button in the middle.
		else if (touch) {
			if (active) active = false;
			else wake();
		} else player.toggle();
	}
	function press(event: PointerEvent) {
		touch = event.pointerType === 'touch';
		if (touch && event.target !== video) wake(); // using a control keeps them all on screen
	}
	function hover(event: PointerEvent) {
		// A finger trembles; only a mouse, or a finger dragging a control, counts as movement.
		if (event.pointerType !== 'touch' || event.target !== video) wake();
	}

	function onkeydown(event: KeyboardEvent) {
		if (mini) return; // the keyboard belongs to the page
		if (event.key === ' ' && choosing && event.target === document.body) {
			event.preventDefault();
			if (!event.repeat) begin(playback.resumePosition);
			return;
		}
		if (choosing || player.error || event.metaKey || event.ctrlKey || event.altKey) return;
		if (event.key === 'Escape' && settings) {
			settings = false;
			return;
		}
		wake();
		const target = event.target as HTMLElement;
		if (event.key === 'Escape') {
			// The press that leaves full screen should do only that.
			if (!event.repeat && !document.fullscreenElement && event.timeStamp - leftFullscreen > 400) shrink();
			return;
		}
		// Leave keys alone where a focused control already gives them a meaning.
		if (target.matches('input, select') || (event.key === ' ' && target.closest('button, a'))) return;
		const actions: Record<string, () => void> = {
			' ': () => player.toggle(),
			k: () => player.toggle(),
			ArrowLeft: () => player.skip(-10),
			ArrowRight: () => player.skip(10),
			ArrowUp: () => player.setVolume(player.volume + 0.1),
			ArrowDown: () => player.setVolume(player.volume - 0.1),
			m: () => player.toggleMute(),
			f: toggleFullscreen,
			c: () => player.subtitles.toggle()
		};
		const action = actions[event.key];
		if (!action) return;
		event.preventDefault();
		// Holding the key down must not flicker between playing and paused.
		if (event.repeat && (event.key === ' ' || event.key === 'k')) return;
		action();
	}

	onMount(() => {
		if (!choosing) begin(0);
		return () => clearTimeout(idle);
	});
</script>

<svelte:window {onkeydown} onpagehide={() => { player.save(); if (player.quality.version) player.leave(); }} />
<svelte:document onfullscreenchange={(e) => { fullscreen = document.fullscreenElement === frame; if (!fullscreen) leftFullscreen = e.timeStamp; }} onvisibilitychange={() => document.hidden && player.save()} />

<!-- svelte-ignore a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
<div bind:this={frame} class="relative h-full overflow-hidden bg-night text-ivory {showControls || mini ? '' : 'cursor-none'}" onpointerdown={press} onpointermove={hover} onpointerleave={() => mini && (active = false)} onfocusin={wake} onclick={releaseKeys}>
	<!-- svelte-ignore a11y_media_has_caption, a11y_click_events_have_key_events -->
	<video bind:this={video} {@attach player.attach} playsinline preload="auto" class="size-full object-contain" onclick={tapVideo}></video>

	{#if cue}
		<p class="pointer-events-none absolute inset-x-6 text-center font-serif leading-snug whitespace-pre-line transition-[bottom] {mini ? 'bottom-3 text-xs' : `text-lg sm:text-2xl phone:text-sm ${showControls ? 'bottom-36 phone:bottom-20' : 'bottom-10 phone:bottom-3'}`}" aria-hidden="true"><span class="box-decoration-clone bg-night/80 px-2 py-0.5">{cue}</span></p>
	{/if}

	{#if mini}
		<MiniControls {player} shown={active || !player.playing} {onexpand} {onclose} />
		{#if player.error}<div role="alert" class="absolute inset-0 z-20 grid place-items-center bg-night/85 text-sm">The film has stopped.</div>{/if}
	{:else}
		<header class="pointer-events-none absolute inset-x-0 top-0 z-30 flex items-center gap-3 bg-linear-to-b from-night/90 to-transparent p-3 pb-10 transition-opacity sm:p-5 sm:pb-12 {showControls ? '' : 'opacity-0'}">
			<a href={back} class="{control} {showControls ? 'pointer-events-auto' : ''}" aria-label="Back to {playback.movie.title}"><ArrowLeft size={22} /></a>
			<div class="min-w-0 phone:hidden">
				<h1 class="truncate text-xl leading-tight font-bold sm:text-2xl">{playback.movie.title}</h1>
				<p class="truncate text-sm text-ivory/80">{playback.movie.director}, {playback.movie.releaseYear}{playback.source.type === 'demo' ? ' · Demo reel' : ''}</p>
			</div>
		</header>

		{#if player.error}
			<div role="alert" class="absolute inset-0 z-20 grid place-items-center bg-night/85 p-6 phone:fixed text-center">
				<div>
					<h2 class="text-3xl font-bold">The film has stopped</h2>
					<p class="mx-auto mt-2 max-w-md">{player.error}</p>
					<div class="mt-6 flex flex-wrap justify-center gap-3">
						{#if easier}<Button onclick={() => player.setQuality(easier.id)}>Play a converted version</Button>{/if}
						<Button variant={easier ? 'light' : 'primary'} onclick={onretry}>Try again</Button>
						{#if player.quality.version}<Button variant="light" onclick={() => player.setQuality('original')}>Play the original</Button>{/if}
					</div>
				</div>
			</div>
		{:else if choosing}
			<ResumePrompt {playback} onresume={() => begin(playback.resumePosition)} onrestart={() => begin(0)} />
		{:else}
			<TouchControls {player} shown={showControls} />
		{/if}
		{#if player.error || choosing}
			<!-- Nothing else belongs over the picture. -->
		{:else if player.waiting && player.playing}
			<div class="pointer-events-none absolute inset-0 grid place-items-center {showControls ? 'pointer-coarse:hidden' : ''}" role="status" aria-label="Loading video"><LoaderCircle size={52} class="animate-spin" /></div>
		{:else if !player.playing}
			<div class="pointer-events-none absolute inset-0 grid place-items-center pointer-coarse:hidden">
				<button class="pointer-events-auto grid size-20 place-items-center bg-burgundy text-ivory transition-colors hover:bg-burgundy-deep" aria-label={player.ended ? 'Watch again' : 'Play'} onclick={() => player.toggle()}>
					{#if player.ended}<RotateCcw size={32} />{:else}<Play size={34} fill="currentColor" />{/if}
				</button>
			</div>
		{/if}

		<div class="absolute inset-x-0 bottom-0 bg-linear-to-t from-night via-night/85 to-transparent px-3 pt-10 pb-[max(0.75rem,env(safe-area-inset-bottom))] phone:pt-4 phone:pb-0 transition-opacity sm:px-5 {showControls ? '' : 'pointer-events-none opacity-0'}" inert={choosing || Boolean(player.error)}>
			{#if settings}<SettingsPanel {player} />{/if}
			<SeekPreview {player} disabled={settings}>
				<input
					type="range" class="seek" min="0" max={player.duration} step="1" value={player.position}
					style:--filled="{(player.position / player.duration) * 100}%"
					aria-label="Seek" aria-valuetext="{timecode(player.position)} of {timecode(player.duration)}"
					oninput={(e) => { player.seek(e.currentTarget.valueAsNumber); wake(); }}
				/>
			</SeekPreview>
			<div class="flex items-center gap-1">
				<button class="{control} pointer-coarse:hidden" aria-label={player.playing ? 'Pause' : 'Play'} onclick={() => player.toggle()}>
					{#if player.playing}<Pause size={24} fill="currentColor" />{:else}<Play size={24} fill="currentColor" />{/if}
				</button>
				<button class="{control} pointer-coarse:hidden" aria-label="Back 10 seconds" onclick={() => player.skip(-10)}><RotateCcw size={21} /></button>
				<button class="{control} pointer-coarse:hidden" aria-label="Forward 10 seconds" onclick={() => player.skip(10)}><RotateCw size={21} /></button>
				<div class="hidden items-center sm:flex">
					<button class={control} aria-label={player.muted ? 'Unmute' : 'Mute'} onclick={() => player.toggleMute()}>
						{#if player.muted || player.volume === 0}<VolumeX size={22} />{:else}<Volume2 size={22} />{/if}
					</button>
					<input type="range" class="seek w-24!" min="0" max="1" step="0.05" value={player.muted ? 0 : player.volume} style:--filled="{(player.muted ? 0 : player.volume) * 100}%" aria-label="Volume" oninput={(e) => player.setVolume(e.currentTarget.valueAsNumber)} />
				</div>
				<p class="numerals ml-2 text-sm whitespace-nowrap sm:ml-4">{timecode(player.position)}<span class="text-ivory/75">{' / '}{timecode(player.duration)}</span></p>
				<div class="ml-auto flex">
					<button class="{control} hidden! sm:grid!" aria-label="Subtitles" aria-pressed={player.subtitles.selected !== 'off'} disabled={!playback.subtitles.length} onclick={() => player.subtitles.toggle()}>
						{#if player.subtitles.selected === 'off'}<CaptionsOff size={22} />{:else}<Captions size={22} class="text-mustard" />{/if}
					</button>
					<button class={control} aria-label="Playback settings" aria-expanded={settings} aria-controls="player-settings" onclick={() => (settings = !settings)}><Settings size={22} /></button>
					<button class={control} aria-label="Mini player" title="Mini player (Esc)" onclick={shrink}><Minimize2 size={21} /></button>
					<button class={control} aria-label={fullscreen ? 'Exit full screen' : 'Full screen'} onclick={toggleFullscreen}>{#if fullscreen}<Minimize size={22} />{:else}<Maximize size={22} />{/if}</button>
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	.seek {
		appearance: none;
		display: block;
		width: 100%;
		height: 1.75rem;
		background: transparent;
		cursor: pointer;
		--track: linear-gradient(to right, var(--color-mustard) var(--filled), rgb(244 235 217 / 0.35) var(--filled));
	}
	.seek:focus-visible {
		outline-color: var(--color-mustard);
		outline-offset: 0;
	}
	.seek::-webkit-slider-runnable-track {
		height: 4px;
		background: var(--track);
	}
	.seek::-moz-range-track {
		height: 4px;
		background: var(--track);
	}
	.seek::-webkit-slider-thumb {
		appearance: none;
		width: 10px;
		height: 18px;
		margin-top: -7px;
		background: var(--color-ivory);
	}
	.seek::-moz-range-thumb {
		width: 10px;
		height: 18px;
		border: 0;
		border-radius: 0;
		background: var(--color-ivory);
	}
</style>
