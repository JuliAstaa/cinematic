import { ApiError, toApiError } from '#lib/services/api.ts';
import { addToWatchlist, getWatchlist, removeFromWatchlist } from '#lib/services/library.ts';
import type { Movie, WatchlistEntry } from '#lib/types/index.ts';
import { toasts } from './toast.svelte.ts';

/** The current account's list, shared by every "My List" button. */
class Watchlist {
	entries = $state.raw<WatchlistEntry[]>([]);
	loading = $state(true);
	error = $state.raw<ApiError>();
	busy = $state.raw<ReadonlySet<string>>(new Set());
	#ids = $derived(new Set(this.entries.map((e) => e.movieId)));
	#run = 0;

	has = (movieId: string) => this.#ids.has(movieId);

	/** Forgets the list when someone signs out. */
	reset() {
		this.#run++;
		this.entries = [];
		this.error = undefined;
		this.loading = true;
	}

	async load() {
		const run = ++this.#run;
		this.loading = true;
		try {
			const entries = await getWatchlist();
			if (run !== this.#run) return;
			this.entries = entries;
			this.error = undefined;
		} catch (e) {
			if (run === this.#run) this.error = toApiError(e);
		}
		if (run === this.#run) this.loading = false;
	}

	async toggle(movie: Movie) {
		if (this.busy.has(movie.id)) return;
		this.busy = new Set([...this.busy, movie.id]);
		const removing = this.has(movie.id);
		try {
			if (removing) await removeFromWatchlist(movie.id);
			else await addToWatchlist(movie.id);
			toasts.show(removing ? `Removed ${movie.title} from My List` : `Added ${movie.title} to My List`, removing ? { action: { label: 'Undo', run: () => void this.toggle(movie) } } : {});
		} catch (e) {
			// 404 and 409 mean another tab got there first; reloading settles it.
			const error = toApiError(e);
			if (error.status !== 404 && error.status !== 409) toasts.show(error.message, { tone: 'error' });
		}
		await this.load();
		this.busy = new Set([...this.busy].filter((id) => id !== movie.id));
	}
}

export const watchlist = new Watchlist();
