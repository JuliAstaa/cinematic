import { untrack } from 'svelte';
import { assetUrl } from '#lib/services/api.ts';
import { saveProgress } from '#lib/services/library.ts';
import type { Playback } from '#lib/types/index.ts';
import { createEngine, type PlaybackEngine } from './engine.ts';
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
	quality = $state('');

	readonly subtitles: Subtitles;
	#engine: PlaybackEngine | undefined;
	#video: HTMLVideoElement | undefined;
	#saved: number;
	#length = $state(0); // seconds; the file's own length once it is known
	#touched = false; // nothing is recorded until the viewer actually plays

	constructor(readonly playback: Playback) {
		this.subtitles = new Subtitles(playback);
		this.position = this.#saved = playback.resumePosition;
		this.#length = playback.duration;
		this.audio = playback.audioTracks[0]?.id ?? '';
		this.quality = playback.qualities[0]?.id ?? '';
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
		try {
			this.#engine = createEngine(video, this.playback, assetUrl(this.playback.source.url));
		} catch (e) {
			this.error = e instanceof Error ? e.message : 'This film cannot be played.';
			return;
		}
		if (this.position) this.#engine.seek(this.position);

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
			error: () =>
				(this.error =
					video.error?.code === MediaError.MEDIA_ERR_NETWORK
						? 'The video could not be loaded. Check the connection to the server, then try again.'
						: 'This browser could not play the file. It may use a format the browser does not support; MP4 with H.264 video and AAC sound works everywhere.')
		};
		for (const [name, handler] of Object.entries(on)) video.addEventListener(name, handler);

		const detachSubtitles = this.subtitles.attach(video);

		return () => {
			detachSubtitles();
			this.save();
			for (const [name, handler] of Object.entries(on)) video.removeEventListener(name, handler);
			this.#engine?.destroy();
			this.#engine = this.#video = undefined;
		};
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
		try {
			await this.#video?.play();
		} catch (e) {
			// Browsers may refuse to start without a click; the Play button stays available.
			if (!(e instanceof DOMException && ['NotAllowedError', 'AbortError'].includes(e.name))) this.error = 'The video could not be played.';
		}
	}
	toggle() {
		if (this.playing) this.#video?.pause();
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
		if (this.#video) this.#video.playbackRate = value;
	}
}
