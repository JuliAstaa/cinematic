import { assetUrl } from '#lib/services/api.ts';
import type { Playback } from '#lib/types/index.ts';
import { createEngine, type PlaybackEngine } from './engine.ts';

const STEP = 2; // seconds of film between frames
const WIDTH = 320; // pixels; twice the size shown is enough for sharp screens
const KEEP = 150; // frames held in memory, about 30 MB
const PATIENCE = 700; // ms before a slow frame gives way to a newer request

/**
 * Still frames of the film for the timeline. A second, silent video reads the same
 * source, so nothing has to be prepared on the server and the film is not disturbed.
 * It is only created once a frame is asked for.
 */
export class FramePreview {
	/** The latest frame, and the time it belongs to. */
	frame = $state.raw<{ at: number; image: HTMLCanvasElement }>();
	/** True when this browser cannot read frames; only the time is shown then. */
	failed = $state(false);

	#video: HTMLVideoElement | undefined;
	#engine: PlaybackEngine | undefined;
	#frames = new Map<number, HTMLCanvasElement>();
	#wanted: number | undefined;
	#loading: number | undefined;
	#timer: ReturnType<typeof setTimeout> | undefined;

	constructor(private playback: Playback) {}

	/** The time of the frame that stands for this moment. */
	static snap = (seconds: number) => Math.floor(seconds / STEP) * STEP;

	show(seconds: number) {
		if (this.failed) return;
		const at = FramePreview.snap(seconds);
		this.#wanted = at;
		const image = this.#frames.get(at);
		if (image) this.frame = { at, image };
		// One frame at a time: sweeping across the bar must not ask for every point on it.
		else if (this.#loading === undefined) this.#load(at);
	}
	/** Stops looking for more frames; those already read are kept. */
	hide() {
		this.#wanted = undefined;
	}
	destroy() {
		clearTimeout(this.#timer);
		this.#wanted = undefined;
		this.#video?.removeEventListener('seeked', this.#read);
		this.#video?.removeEventListener('error', this.#fail);
		this.#engine?.destroy();
		this.#frames.clear();
	}

	#load(at: number) {
		if (!this.#engine) {
			const video = (this.#video = document.createElement('video'));
			video.muted = true;
			video.playsInline = true;
			video.preload = 'metadata'; // leave the connection to the film itself
			video.addEventListener('seeked', this.#read);
			video.addEventListener('error', this.#fail);
			try {
				this.#engine = createEngine(video, this.playback, assetUrl(this.playback.source.url));
			} catch {
				return this.#fail();
			}
		}
		this.#loading = at;
		this.#engine.seek(at);
		clearTimeout(this.#timer);
		this.#timer = setTimeout(this.#next, PATIENCE);
	}

	#read = () => {
		const video = this.#video;
		if (!video?.videoWidth || this.#loading === undefined) return;
		const image = document.createElement('canvas');
		image.width = WIDTH;
		image.height = Math.round((WIDTH * video.videoHeight) / video.videoWidth);
		image.getContext('2d')?.drawImage(video, 0, 0, image.width, image.height);
		const at = this.#loading;
		this.#loading = undefined;
		clearTimeout(this.#timer);
		this.#frames.set(at, image);
		if (this.#frames.size > KEEP) this.#frames.delete(this.#frames.keys().next().value!);
		if (this.#wanted !== undefined) this.frame = { at, image };
		this.#next();
	};
	/** Moves on to the newest request, if it is still missing. */
	#next = () => {
		const at = this.#wanted;
		if (at !== undefined && at !== this.#loading && !this.#frames.has(at)) this.#load(at);
		else if (this.#loading !== undefined) this.#timer = setTimeout(this.#next, PATIENCE);
	};
	#fail = () => {
		clearTimeout(this.#timer);
		this.failed = true;
	};
}
