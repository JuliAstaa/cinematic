import type { Cue, Subtitle, SubtitleSearch } from '#lib/types/index.ts';
import { get, request, send } from './api.ts';

const film = (id: string) => `/admin/movies/${encodeURIComponent(id)}/subtitles`;

export const getCues = (movieId: string, id: string) => get<Cue[]>(`/movies/${encodeURIComponent(movieId)}/subtitles/${encodeURIComponent(id)}`);

export const listSubtitles = (movieId: string) => get<Subtitle[]>(film(movieId));
export const uploadSubtitle = (movieId: string, file: File, language: string) =>
	send<Subtitle>('POST', film(movieId), { filename: file.name, language }, file, () => {}, new AbortController().signal);
/** Searches by the film's title and year, or by an IMDb link when one is given. */
export const findSubtitles = (movieId: string, imdb = '') => get<SubtitleSearch>(`${film(movieId)}/search`, { imdb });
export const fetchSubtitle = async (movieId: string, imdbId: string, id: string) => {
	await request('POST', `${film(movieId)}/online`, { body: { imdbId, id } });
};
export const removeSubtitle = async (movieId: string, id: string) => {
	await request('DELETE', `${film(movieId)}/${encodeURIComponent(id)}`);
};
