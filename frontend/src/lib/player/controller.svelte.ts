import { untrack } from 'svelte';
import { assetUrl } from '#lib/services/api.ts';
import { saveProgress } from '#lib/services/library.ts';
import { leaveConversion } from '#lib/services/movies.ts';
import type { Playback } from '#lib/types/index.ts';
import { ConvertedEngine, createEngine, type PlaybackEngine } from './engine.ts';
import { Quality } from './quality.svelte.ts';
import { Subtitles } from './subtitles.svelte.ts';

const SAVE_EVERY = 10; // seconds of film between saves
export const SPEEDS = [0.5, 0.75, 1, 1.25, 1.5, 2];

/** Reactive playback state, independent of how the controls look. */
export class PlayerController {
	playing = $state(false);
	waiting = $state(false);
	ended = $state(false);
	position = $state(0);
	volume = $state(1);
	muted = $state(false);
	speed = $state(1);
	error = $state('');
	audio = $state('');

	readonly subtitles: Subtitles;
	readonly quality: Quality;
	readonly #id = Math.random().toString(36).slice(2, 12); // tells the server which player is asking
	#engine: PlaybackEngine | undefined;
	#video: HTMLVideoElement | undefined;
	#saved: number;
	#length = $state(0); // seconds; the file's own length once it is known
	#touched = false; // nothing is recorded until the viewer actually plays

	constructor(readonly playback: Playback) {
		this.subtitles = new Subtitles(playback);
		this.quality = new Quality(playback);
		this.position = this.#saved = playback.resumePosition;
		this.#length = playback.duration;
		this.audio = playback.audioTracks[0]?.id ?? '';
	}
	get duration() {
		return this.#length;
	}

	/**
	 * Svelte attachment for the video element. Attachments rerun when state they read
	 * changes, which would restart the film, so setup is untracked.
	 */
	attach = (video: HTMLVideoElement) => untrack(() => this.#connect(video));

	#connect(video: HTMLVideoElement) {
		this.#video = video;
		this.#open(video);

		const on = {
			play: () => {
				this.playing = this.#touched = true;
				this.ended = false;
			},
			playing: () => (this.waiting = false),
			waiting: () => (this.waiting = true),
			canplay: () => (this.waiting = false),
			pause: () => {
				if (video.ended) return; // a reel loop, handled by "ended"
				this.playing = false;
				this.save();
			},
			timeupdate: () => this.#tick(),
			ended: () => {
				if (this.#engine?.handleEnded()) this.#finish();
			},
			volumechange: () => {
				this.volume = video.volume;
				this.muted = video.muted;
			},
			durationchange: () => {
				const length = this.#engine?.length;
				if (length) this.#length = length;
			},
			ratechange: () => (this.speed = video.playbackRate),
			error: () => {
				// Problems with a converted version are reported by its engine.
				if (this.quality.version && !video.src) return;
				this.#fail(
					video.error?.code === MediaError.MEDIA_ERR_NETWORK
						? 'The video could not be loaded. Check the connection to the server, then try again.'
						: this.quality.adjustable && !this.quality.version
							? 'This browser cannot play the file as it was uploaded.'
							: 'This browser could not play the file. It may use a format the browser does not support; MP4 with H.264 video and AAC sound works everywhere.'
				);
			}
		};
		for (const [name, handler] of Object.entries(on)) video.addEventListener(name, handler);

		const detachSubtitles = this.subtitles.attach(video);

		return () => {
			detachSubtitles();
			this.save();
			for (const [name, handler] of Object.entries(on)) video.removeEventListener(name, handler);
			this.#engine?.destroy();
			this.#engine = this.#video = undefined;
			if (this.quality.version) this.leave();
		};
	}

	/** Points the video at the chosen version, at the current moment of the film. */
	#open(video: HTMLVideoElement) {
		const { source } = this.playback;
		const { version } = this.quality;
		if (version) {
			const url = assetUrl(`${source.convertedUrl}/${this.#id}/${version}/index.m3u8`);
			const engine: PlaybackEngine = new ConvertedEngine(video, url, this.position, (message) => {
				if (this.#engine === engine) this.#fail(message);
			});
			this.#engine = engine;
			return;
		}
		this.#engine = createEngine(video, this.playback, assetUrl(source.url));
		if (this.position) this.#engine.seek(this.position);
	}
	#fail(message: string) {
		this.#video?.pause();
		this.playing = this.waiting = false;
		this.error = message;
	}

	/** Frees the server's converter. If the film goes on after all, it starts again by itself. */
	leave() {
		if (this.playback.source.convertedUrl) void leaveConversion(this.playback.source.convertedUrl, this.#id);
	}

	setQuality(id: string) {
		this.#switch(() => this.quality.choose(id));
	}
	setLimits(height: number, kbps: number) {
		this.#switch(() => this.quality.limit(height, kbps));
	}
	/** Changes the version without losing the place, the speed or whether the film is running. */
	#switch(change: () => void) {
		const before = this.quality.version;
		change();
		if (!this.#video || (before === this.quality.version && !this.error)) return;
		const running = this.playing || this.error !== '';
		const { speed } = this;
		this.error = '';
		this.#engine?.destroy();
		if (before && !this.quality.version) this.leave();
		this.#open(this.#video);
		this.setSpeed(speed);
		if (running) void this.play();
	}

	#tick() {
		if (!this.#engine || this.ended) return;
		this.position = this.#engine.position;
		if (this.position >= this.duration) this.#finish();
		else if (Math.abs(this.position - this.#saved) >= SAVE_EVERY) this.save();
	}
	#finish() {
		if (this.ended) return;
		this.ended = true;
		this.playing = false;
		this.position = this.duration;
		this.#video?.pause();
		this.save();
	}

	/** Records the position. A failed save is retried by the next one. */
	save() {
		if (!this.#touched || this.position === this.#saved) return;
		const position = (this.#saved = this.position);
		saveProgress(this.playback.movie.id, position, this.duration).catch(() => {
			if (this.#saved === position) this.#saved = -Infinity;
		});
	}

	async play() {
		if (this.ended) this.seek(0);
		const engine = this.#engine;
		if (engine?.ready) {
			this.playing = this.waiting = true;
			await engine.ready;
			// Paused, switched or closed while the source was being opened.
			if (engine !== this.#engine || !this.playing) return;
		}
		try {
			await this.#video?.play();
		} catch (e) {
			// Browsers may refuse to start without a click; the Play button stays available.
			if (this.#video?.paused && engine === this.#engine) this.playing = this.waiting = false;
			if (!(e instanceof DOMException && ['NotAllowedError', 'AbortError'].includes(e.name))) this.error = 'The video could not be played.';
		}
	}
	toggle() {
		if (this.playing) {
			// No event follows when the video had not started yet.
			if (this.#video?.paused) this.playing = this.waiting = false;
			this.#video?.pause();
		}
		else void this.play();
	}
	seek(seconds: number) {
		const to = Math.min(Math.max(0, seconds), this.duration);
		this.ended = false;
		// Stop just short of the end so the film finishes by playing.
		this.#engine?.seek(Math.min(to, this.duration - 0.5));
		this.position = to;
	}
	skip(seconds: number) {
		this.seek(this.position + seconds);
	}
	setVolume(value: number) {
		if (!this.#video) return;
		this.#video.volume = Math.min(Math.max(0, value), 1);
		this.#video.muted = value <= 0;
	}
	toggleMute() {
		if (!this.#video) return;
		if (this.muted && this.volume === 0) this.#video.volume = 0.5;
		this.#video.muted = !this.muted;
	}
	setSpeed(value: number) {
		// The default too, because a new source goes back to it.
		if (this.#video) this.#video.playbackRate = this.#video.defaultPlaybackRate = value;
	}
}
