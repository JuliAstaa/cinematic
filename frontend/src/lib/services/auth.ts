import type { User } from '#lib/types/index.ts';
import { ApiError, get, request } from './api.ts';

/** The signed-in account, or undefined when there is none. */
export async function currentUser() {
	try {
		return await get<User>('/auth/me');
	} catch (e) {
		if (e instanceof ApiError && e.status === 401) return undefined;
		throw e;
	}
}
export const signIn = async (username: string, password: string) => (await request<User>('POST', '/auth/login', { body: { username, password } })).data;
export const signOut = async () => {
	await request('POST', '/auth/logout');
};
export const changePassword = async (currentPassword: string, newPassword: string) => {
	await request('PUT', '/auth/password', { body: { currentPassword, newPassword } });
};
