import type { Playback } from '#lib/types/index.ts';

const CHOICE = 'quality'; // the last choice, kept in this browser
const LIMITS = 'quality-custom';

export const RATES = [300, 500, 800, 1500, 2500, 4000, 6000, 8000, 12000, 20000]; // kilobits per second

/** Which version of the film to play: as uploaded, a preset, or the viewer's own limits. */
export class Quality {
	/** "original", a preset such as "720-4000", or "custom". */
	selected = $state('original');
	height = $state(480);
	kbps = $state(1500);
	/** Picture heights this film can be shown at. */
	readonly heights: number[];

	constructor(private playback: Playback) {
		this.heights = playback.qualities.flatMap((q) => Number(/^(\d+)-\d+$/.exec(q.id)?.[1]) || []);
		if (!this.adjustable) {
			this.selected = playback.qualities[0]?.id ?? 'original';
			return;
		}
		const [height, kbps] = (localStorage.getItem(LIMITS) ?? '').split('-').map(Number);
		if (kbps && RATES.includes(kbps)) this.kbps = kbps;
		// A small film cannot offer every height, so take the nearest below.
		this.height = this.heights.find((h) => h <= (height || this.height)) ?? this.heights.at(-1)!;
		const last = localStorage.getItem(CHOICE);
		if (last === 'custom' || playback.qualities.some((q) => q.id === last)) this.selected = last!;
	}
	/** Whether the server can make other versions. */
	get adjustable() {
		return Boolean(this.playback.source.convertedUrl);
	}
	/** The version to ask the server for, or nothing for the film as uploaded. */
	get version() {
		if (!this.adjustable || this.selected === 'original') return undefined;
		return this.selected === 'custom' ? `${this.height}-${this.kbps}` : this.selected;
	}
	/** The most data this choice uses, picture and sound together. */
	get gigabytesPerHour() {
		const kbps = Number(this.version?.split('-')[1]);
		return kbps ? ((kbps + 160) * 3600) / 8e6 : undefined;
	}
	choose(id: string) {
		this.selected = id;
		if (this.adjustable) localStorage.setItem(CHOICE, id);
	}
	limit(height: number, kbps: number) {
		this.height = height;
		this.kbps = kbps;
		localStorage.setItem(LIMITS, `${height}-${kbps}`);
	}
}
