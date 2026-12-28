import { toApiError, whenSignedOut, type ApiError } from '#lib/services/api.ts';
import { currentUser, signIn, signOut } from '#lib/services/auth.ts';
import type { User } from '#lib/types/index.ts';

/** Who is signed in. The session itself is a cookie that scripts cannot read. */
class Session {
	user = $state.raw<User>();
	/** True once the server has said whether anyone is signed in. */
	ready = $state(false);
	error = $state.raw<ApiError>();
	userId = $derived(this.user?.id ?? '');

	constructor() {
		whenSignedOut(() => (this.user = undefined));
	}

	async load() {
		this.error = undefined;
		try {
			this.user = await currentUser();
			this.ready = true;
		} catch (e) {
			this.error = toApiError(e);
		}
	}
	async signIn(username: string, password: string) {
		this.user = await signIn(username, password);
	}
	async signOut() {
		await signOut();
		this.user = undefined;
	}
}

export const session = new Session();
