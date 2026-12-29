import { toApiError, type ApiError } from '#lib/services/api.ts';
import { getPlayback } from '#lib/services/movies.ts';
import type { Playback } from '#lib/types/index.ts';

/** The film being shown. It belongs to the app rather than a page, so it can go on in the mini player. */
class Cinema {
	movieId = $state('');
	playback = $state.raw<Playback>();
	error = $state.raw<ApiError>();
	/** True when the film should stay on screen away from its own page. */
	mini = $state(false);
	#run = 0;

	/** Shows a film on its own page, carrying on if it is already playing. */
	open(movieId: string) {
		this.mini = false;
		if (movieId !== this.movieId || !this.playback) void this.load(movieId);
	}
	async load(movieId = this.movieId) {
		const run = ++this.#run;
		this.movieId = movieId;
		this.playback = this.error = undefined;
		try {
			const playback = await getPlayback(movieId);
			if (run === this.#run) this.playback = playback;
		} catch (e) {
			if (run === this.#run) this.error = toApiError(e);
		}
	}
	close() {
		this.#run++;
		this.movieId = '';
		this.playback = this.error = undefined;
		this.mini = false;
	}
}

export const cinema = new Cinema();
