import type { Playback } from '#lib/types/index.ts';

/**
 * How the player drives a source. The interface speaks in film time, so the
 * controls never need to know what sits behind the video element.
 */
export interface PlaybackEngine {
	/** Seconds into the film. */
	readonly position: number;
	/** Seconds the film lasts, or undefined to trust the catalogue. */
	readonly length: number | undefined;
	seek(seconds: number): void;
	/** True once the film itself, not just the current stream, has finished. */
	handleEnded(): boolean;
	destroy(): void;
}

/** Plays a file the browser can decode on its own. */
export class DirectPlayEngine implements PlaybackEngine {
	constructor(
		protected video: HTMLVideoElement,
		url: string
	) {
		video.src = url;
	}
	get position() {
		return this.video.currentTime;
	}
	get length(): number | undefined {
		return Number.isFinite(this.video.duration) ? this.video.duration : undefined;
	}
	seek(seconds: number) {
		this.video.currentTime = seconds;
	}
	handleEnded() {
		return true;
	}
	destroy() {
		this.video.removeAttribute('src');
		this.video.load();
	}
}

/**
 * Loops a short reel for the full running time of the film, so seeking, resuming
 * and progress behave as they will with real media.
 */
export class DemoReelEngine extends DirectPlayEngine {
	#base = 0; // film time at which the current loop began
	#pending: number | undefined; // a seek made before the reel's length is known

	constructor(
		video: HTMLVideoElement,
		url: string,
		private duration: number
	) {
		super(video, url);
		video.addEventListener('loadedmetadata', this.#ready);
	}
	#ready = () => {
		if (this.#pending !== undefined) this.seek(this.#pending);
	};
	get position() {
		return Math.min(this.#pending ?? this.#base + this.video.currentTime, this.duration);
	}
	get length() {
		return undefined; // the reel is shorter than the film it stands for
	}
	seek(seconds: number) {
		const reel = this.video.duration;
		if (!Number.isFinite(reel)) {
			this.#pending = seconds;
			return;
		}
		this.#pending = undefined;
		this.#base = Math.floor(seconds / reel) * reel;
		this.video.currentTime = seconds - this.#base;
	}
	handleEnded() {
		if (this.position >= this.duration) return true;
		this.#base += this.video.duration;
		this.video.currentTime = 0;
		void this.video.play();
		return false;
	}
	destroy() {
		this.video.removeEventListener('loadedmetadata', this.#ready);
		super.destroy();
	}
}

export function createEngine(video: HTMLVideoElement, playback: Playback, url: string): PlaybackEngine {
	switch (playback.source.type) {
		case 'demo':
			return new DemoReelEngine(video, url, playback.duration);
		case 'direct':
			return new DirectPlayEngine(video, url);
		case 'hls':
			// Add an HlsEngine here (hls.js, or native HLS in Safari).
			throw new Error('HLS playback is not available yet.');
	}
}
