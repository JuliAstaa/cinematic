import type Hls from 'hls.js';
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
	/** Settles when the video element has been given its source; missing when it has one at once. */
	readonly ready?: Promise<void>;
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

/** Plays a version that the server converts while it is being watched. */
export class ConvertedEngine implements PlaybackEngine {
	readonly ready: Promise<void>;
	#hls: Hls | undefined;
	#closed = false;
	#pending: number | undefined; // a seek made before the video can follow it

	constructor(
		private video: HTMLVideoElement,
		url: string,
		from: number,
		private onproblem: (message: string) => void
	) {
		this.#pending = from;
		video.addEventListener('loadedmetadata', this.#loaded);
		this.ready = this.#open(url, from).catch(() => onproblem('The player could not be loaded. Check the connection, then try again.'));
	}
	async #open(url: string, from: number) {
		const { default: Hls } = await import('hls.js/light');
		if (this.#closed) return;
		if (!Hls.isSupported()) {
			this.video.src = url; // iPhones play these streams themselves
			return;
		}
		const patient = { maxTimeToFirstByteMs: 60_000, maxLoadTimeMs: 120_000, timeoutRetry: null, errorRetry: { maxNumRetry: 4, retryDelayMs: 1000, maxRetryDelayMs: 8000 } };
		const hls = (this.#hls = new Hls({
			startPosition: from,
			maxBufferLength: 30,
			fragLoadPolicy: { default: patient }, // a busy server needs a while for each piece
			xhrSetup: (xhr) => void (xhr.withCredentials = true)
		}));
		let recovered = false;
		hls.on(Hls.Events.ERROR, (_, e) => {
			if (!e.fatal) return;
			if (e.type === Hls.ErrorTypes.MEDIA_ERROR && !recovered) {
				recovered = true;
				hls.recoverMediaError();
			} else if (e.response?.code === 503) this.onproblem('The server is already converting as many films as it can. Choose Original quality, or try again later.');
			else this.onproblem('The converted film could not be loaded. Try again, or choose Original quality.');
		});
		const attached = new Promise<void>((resolve) => hls.once(Hls.Events.MEDIA_ATTACHED, () => resolve()));
		hls.loadSource(url);
		hls.attachMedia(this.video);
		await attached;
	}
	#loaded = () => {
		const to = this.#pending;
		this.#pending = undefined;
		if (to !== undefined && Math.abs(this.video.currentTime - to) > 0.5) this.video.currentTime = to;
	};
	get position() {
		return this.#pending ?? this.video.currentTime;
	}
	get length() {
		return Number.isFinite(this.video.duration) ? this.video.duration : undefined;
	}
	seek(seconds: number) {
		if (this.video.readyState === 0) this.#pending = seconds;
		else this.video.currentTime = seconds;
	}
	handleEnded() {
		return true;
	}
	destroy() {
		this.#closed = true;
		this.video.removeEventListener('loadedmetadata', this.#loaded);
		this.#hls?.destroy();
		this.video.removeAttribute('src');
		this.video.load();
	}
}

export function createEngine(video: HTMLVideoElement, playback: Playback, url: string): PlaybackEngine {
	switch (playback.source.type) {
		case 'demo':
			return new DemoReelEngine(video, url, playback.duration);
		case 'direct':
			return new DirectPlayEngine(video, url);
	}
}
