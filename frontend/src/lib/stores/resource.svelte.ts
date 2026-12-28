import { toApiError, type ApiError } from '#lib/services/api.ts';
import { session } from './session.svelte.ts';

/**
 * Loads data for a component and reloads when any reactive value read by `load`
 * changes, or when the account changes. Late replies to old requests are ignored.
 * Must be called while a component initialises.
 */
export function resource<T>(load: () => Promise<T>) {
	let data = $state.raw<T>();
	let error = $state.raw<ApiError>();
	let loading = $state(true);
	let version = $state(0);
	let run = 0;

	$effect(() => {
		void version;
		void session.userId;
		const id = ++run;
		loading = true;
		load().then(
			(value) => {
				if (id !== run) return;
				data = value;
				error = undefined;
				loading = false;
			},
			(e) => {
				if (id !== run) return;
				error = toApiError(e);
				loading = false;
			}
		);
		return () => void run++;
	});

	return {
		get data() {
			return data;
		},
		/** Replaces the data locally, for example after deleting a row. */
		set data(value) {
			data = value;
		},
		get error() {
			return error;
		},
		get loading() {
			return loading;
		},
		reload: () => void version++
	};
}
