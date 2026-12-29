import type { Genre, Movie, MovieDetail, MovieQuery, Page, Playback } from '#lib/types/index.ts';
import { get, request } from './api.ts';

const movie = (id: string) => `/movies/${encodeURIComponent(id)}`;

export async function listMovies(query: MovieQuery = {}): Promise<Page<Movie>> {
	const { data, meta } = await request<Movie[]>('GET', '/movies', { query: { ...query } });
	return { items: data, total: meta?.total ?? data.length, years: meta?.years ?? [] };
}
export const getMovie = (id: string) => get<MovieDetail>(movie(id));
export const getFeatured = () => get<MovieDetail>('/movies/featured');
export const listGenres = () => get<Genre[]>('/genres');
export const getPlayback = (id: string) => get<Playback>(`${movie(id)}/playback`);

/** Tells the server that a player no longer needs its converted film. Without it, the server waits a while. */
export const leaveConversion = (convertedUrl: string, player: string) =>
	request('DELETE', `${convertedUrl.replace(/^\/api\/v1/, '')}/${player}`, { keepalive: true }).catch(() => {});
