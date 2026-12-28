import type { Dashboard, MediaEntry, MetadataResult, MovieDetail, MovieInput, MovieQuery, Page, User, UserInput } from '#lib/types/index.ts';
import { get, request } from './api.ts';

const movie = (id: string) => `/admin/movies/${encodeURIComponent(id)}`;

export const getDashboard = () => get<Dashboard>('/admin/dashboard');
/** Whether films can really be uploaded, or the server only simulates files. */
export const getCapabilities = () => get<{ uploads: boolean }>('/admin/capabilities');
export const listMedia = () => get<MediaEntry[]>('/admin/media');
export const searchMetadata = (q: string) => get<MetadataResult[]>('/admin/metadata/search', { q });

export async function listAdminMovies(query: MovieQuery = {}): Promise<Page<MovieDetail>> {
	const { data, meta } = await request<MovieDetail[]>('GET', '/admin/movies', { query: { ...query } });
	return { items: data, total: meta?.total ?? data.length, years: meta?.years ?? [] };
}
export const createMovie = async (body: MovieInput) => (await request<MovieDetail>('POST', '/admin/movies', { body })).data;
export const updateMovie = async (id: string, body: MovieInput) => (await request<MovieDetail>('PUT', movie(id), { body })).data;
export const deleteMovie = async (id: string) => {
	await request('DELETE', movie(id));
};

export const listUsers = () => get<User[]>('/admin/users');
export const createUser = async (body: UserInput) => (await request<User>('POST', '/admin/users', { body })).data;
export const resetPassword = async (id: string, password: string) => {
	await request('PUT', `/admin/users/${encodeURIComponent(id)}/password`, { body: { password } });
};
export const deleteUser = async (id: string) => {
	await request('DELETE', `/admin/users/${encodeURIComponent(id)}`);
};
