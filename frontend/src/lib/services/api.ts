// The only module that knows how the Go API is reached. Components call the
// feature services beside it, never this client directly.

// Empty means the API shares this site's address, through the dev or production proxy.
const BASE = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '');

export class ApiError extends Error {
	constructor(
		readonly status: number,
		readonly code: string,
		message: string,
		/** Validation messages keyed by field name. */
		readonly fields: Record<string, string> = {}
	) {
		super(message);
	}
}

export function toApiError(e: unknown): ApiError {
	return e instanceof ApiError ? e : new ApiError(0, 'unexpected', 'Something went wrong in the app. Try again.');
}

let onSignedOut = () => {};
/** Registers what happens when the server no longer recognises the session. */
export function whenSignedOut(callback: () => void) {
	onSignedOut = callback;
}

interface Options {
	body?: unknown;
	query?: Record<string, string | number | undefined>;
	/** Lets the request finish after the page closes. */
	keepalive?: boolean;
}
interface Envelope<T> {
	data: T;
	meta?: { total: number; years: number[] };
}

function address(path: string, query: Options['query'] = {}) {
	const url = new URL(`${BASE}/api/v1${path}`, location.origin);
	for (const [key, value] of Object.entries(query)) if (value !== undefined && value !== '') url.searchParams.set(key, String(value));
	return url;
}

function failure(status: number, payload: any) {
	const error = payload?.error;
	if (error?.code === 'signed_out') onSignedOut();
	return new ApiError(status, error?.code ?? 'http_error', error?.message ?? `The server replied with an error (${status}).`, error?.fields);
}

export async function request<T>(method: string, path: string, options: Options = {}): Promise<Envelope<T>> {
	const url = address(path, options.query);
	const headers: Record<string, string> = {};
	if (options.body !== undefined) headers['Content-Type'] = 'application/json';

	let response: Response;
	try {
		response = await fetch(url, {
			method,
			headers,
			credentials: 'include',
			keepalive: options.keepalive,
			body: options.body === undefined ? undefined : JSON.stringify(options.body)
		});
	} catch {
		throw new ApiError(0, 'offline', 'The archive server is not answering. Check that the API is running, then try again.');
	}
	if (response.status === 204) return { data: undefined as T };
	const payload = await response.json().catch(() => null);
	if (!response.ok) throw failure(response.status, payload);
	return payload as Envelope<T>;
}

/** Uploads a file. fetch cannot report upload progress, so this uses XMLHttpRequest. */
export function send<T>(method: string, path: string, query: Options['query'], file: File, onprogress: (part: number) => void, signal: AbortSignal) {
	return new Promise<T>((resolve, reject) => {
		const xhr = new XMLHttpRequest();
		xhr.open(method, address(path, query));
		xhr.withCredentials = true;
		xhr.responseType = 'json';
		xhr.setRequestHeader('Content-Type', 'application/octet-stream');
		xhr.upload.onprogress = (e) => onprogress(e.total ? e.loaded / e.total : 0);
		xhr.onload = () => (xhr.status < 300 ? resolve(xhr.response?.data) : reject(failure(xhr.status, xhr.response)));
		xhr.onerror = () => reject(new ApiError(0, 'offline', 'The archive server is not answering.'));
		xhr.onabort = () => reject(new ApiError(0, 'aborted', 'The upload was cancelled.'));
		signal.addEventListener('abort', () => xhr.abort());
		xhr.send(file);
	});
}

export const get = async <T>(path: string, query?: Options['query']) => (await request<T>('GET', path, { query })).data;

/** Artwork and video paths from the API are relative to its own address. */
export const assetUrl = (path: string) => (/^\/(assets|api)\//.test(path) ? BASE + path : path);
