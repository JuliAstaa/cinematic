import { sampleCue } from '#lib/mock/subtitles.ts';
import { getCues } from '#lib/services/subtitles.ts';
import type { Cue, Playback, Track } from '#lib/types/index.ts';

const LANGUAGE = 'subtitle-language'; // the last choice, kept in this browser
const offsetKey = (id: string) => `subtitle-offset:${id}`;

/** The chosen subtitle and what it says at a given moment. */
export class Subtitles {
	selected = $state('off');
	/** Seconds the text is held back; negative shows it earlier. */
	offset = $state(0);
	error = $state('');
	#cues = $state.raw<Cue[]>([]);
	#native: TextTrack | undefined;

	constructor(private playback: Playback) {
		const language = localStorage.getItem(LANGUAGE);
		const usual = language && this.tracks.find((t) => t.language === language);
		if (usual) void this.select(usual.id);
	}
	get tracks() {
		return this.playback.subtitles;
	}
	get track(): Track | undefined {
		return this.tracks.find((t) => t.id === this.selected);
	}

	async select(id: string) {
		this.selected = id;
		this.#cues = [];
		this.error = '';
		const { track } = this;
		this.offset = Number(localStorage.getItem(offsetKey(id))) || 0;
		if (!track) localStorage.removeItem(LANGUAGE);
		if (!track?.language) return; // off, or a sample
		localStorage.setItem(LANGUAGE, track.language);
		try {
			const cues = await getCues(this.playback.movie.id, id);
			if (this.selected === id) this.#cues = cues;
		} catch {
			if (this.selected === id) this.error = 'These subtitles could not be loaded. Choose them again to retry.';
		}
	}
	toggle() {
		void this.select(this.selected === 'off' ? (this.tracks[0]?.id ?? 'off') : 'off');
	}
	shift(seconds: number) {
		this.offset = Math.round((this.offset + seconds) * 10) / 10;
		if (this.offset) localStorage.setItem(offsetKey(this.selected), String(this.offset));
		else localStorage.removeItem(offsetKey(this.selected));
	}

	/** The words on screen at a point in the film. */
	at(position: number) {
		const { track } = this;
		if (!track) return '';
		if (!track.language) return sampleCue(track.id, position);
		const t = position - this.offset;
		return this.#cues.filter((c) => c.start <= t && t < c.end).map((c) => c.text).join('\n');
	}

	/**
	 * iPhones show only the video itself in full screen, so there the words are
	 * handed to the browser's own subtitle display.
	 */
	attach(video: HTMLVideoElement) {
		const enter = () => {
			if (!this.#cues.length) return;
			this.#native ??= video.addTextTrack('subtitles', 'Subtitles');
			this.#native.mode = 'showing';
			this.#clear();
			for (const c of this.#cues) {
				if (c.end + this.offset <= 0) continue;
				const text = c.text.replace(/&/g, '&amp;').replace(/</g, '&lt;');
				this.#native.addCue(new VTTCue(Math.max(0, c.start + this.offset), c.end + this.offset, text));
			}
		};
		const leave = () => {
			this.#clear();
			if (this.#native) this.#native.mode = 'disabled';
		};
		video.addEventListener('webkitbeginfullscreen', enter);
		video.addEventListener('webkitendfullscreen', leave);
		return () => {
			video.removeEventListener('webkitbeginfullscreen', enter);
			video.removeEventListener('webkitendfullscreen', leave);
		};
	}
	#clear() {
		for (const cue of [...(this.#native?.cues ?? [])]) this.#native?.removeCue(cue);
	}
}
