import { toApiError } from '#lib/services/api.ts';
import { uploadFile } from '#lib/services/upload.ts';

export interface Upload {
	id: number;
	movieId: string;
	title: string;
	file: File;
	state: 'waiting' | 'sending' | 'done' | 'failed';
	/** 0 to 1. */
	sent: number;
	problem: string;
}

/**
 * Film files on their way to the server, sent one at a time. The queue belongs to the
 * app rather than a page, so it carries on while the admin visits other pages.
 */
class Uploads {
	items = $state.raw<Upload[]>([]);
	/** Counts finished uploads; lists read it to refresh when a file arrives. */
	finished = $state(0);
	current = $derived(this.items.find((u) => u.state === 'sending'));
	waiting = $derived(this.items.filter((u) => u.state === 'waiting').length);
	busy = $derived(this.current !== undefined || this.waiting > 0);
	#next = 0;
	#stop: AbortController | undefined;

	forMovie = (movieId: string) => this.items.find((u) => u.movieId === movieId);

	/** Queues a film's file in place of any other upload for the same film. */
	add(movie: { id: string; title: string }, file: File) {
		this.removeMovie(movie.id);
		this.items = [...this.items, { id: this.#next++, movieId: movie.id, title: movie.title, file, state: 'waiting', sent: 0, problem: '' }];
		void this.#run();
	}
	retry(id: number) {
		this.#change(id, { state: 'waiting', sent: 0, problem: '' });
		void this.#run();
	}
	/** Takes an upload off the list, cancelling it if it has not finished. */
	remove(id: number) {
		const sending = this.current?.id === id;
		this.items = this.items.filter((u) => u.id !== id);
		if (sending) this.#stop?.abort();
	}
	removeMovie(movieId: string) {
		const upload = this.forMovie(movieId);
		if (upload) this.remove(upload.id);
	}
	clear() {
		this.items = [];
		this.#stop?.abort();
	}

	#change(id: number, change: Partial<Upload>) {
		this.items = this.items.map((u) => (u.id === id ? { ...u, ...change } : u));
	}

	async #run() {
		if (this.#stop) return; // already working through the queue
		for (let next; (next = this.items.find((u) => u.state === 'waiting')); ) {
			const { id, movieId, file } = next;
			this.#stop = new AbortController();
			this.#change(id, { state: 'sending' });
			try {
				await uploadFile(movieId, file, (sent) => this.#change(id, { sent }), this.#stop.signal);
				this.#change(id, { state: 'done', sent: 1 });
				this.finished++;
			} catch (e) {
				// A cancelled upload has already left the list, so this changes nothing then.
				const error = toApiError(e);
				this.#change(id, { state: 'failed', problem: error.fields['media.filename'] ?? error.message });
			}
		}
		this.#stop = undefined;
	}
}

export const uploads = new Uploads();
