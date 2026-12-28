// Per-account data: the watchlist and viewing progress.
import type { ProgressEntry, WatchlistEntry, WatchlistItem } from '#lib/types/index.ts';
import { get, request } from './api.ts';

export const getWatchlist = () => get<WatchlistEntry[]>('/watchlist');
export const addToWatchlist = async (movieId: string) => (await request<WatchlistItem>('POST', '/watchlist', { body: { movieId } })).data;
export const removeFromWatchlist = async (movieId: string) => {
	await request('DELETE', `/watchlist/${encodeURIComponent(movieId)}`);
};

// Leaving the player saves and navigates at once, so reads wait for the last write.
let lastSave: Promise<unknown> = Promise.resolve();

export function saveProgress(movieId: string, currentPosition: number, duration: number) {
	const save = lastSave.then(() =>
		request('PUT', `/progress/${encodeURIComponent(movieId)}`, { body: { currentPosition, duration }, keepalive: true })
	);
	lastSave = save.catch(() => {});
	return save;
}
export async function getHistory() {
	await lastSave;
	return get<ProgressEntry[]>('/progress');
}
export const clearProgress = async (movieId: string) => {
	await request('DELETE', `/progress/${encodeURIComponent(movieId)}`);
};
