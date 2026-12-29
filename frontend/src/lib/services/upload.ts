import type { MediaFormat, MovieDetail } from '#lib/types/index.ts';
import { ApiError, send } from './api.ts';

/** What is wrong with a chosen file, or '' when it looks like a film. */
export async function fileProblem(file: File): Promise<string> {
	const format = formatOf(file.name);
	if (!format) return 'Choose an MKV or MP4 file.';
	const head = new Uint8Array(await file.slice(0, 8).arrayBuffer());
	const real = format === 'MP4' ? String.fromCharCode(...head.slice(4, 8)) === 'ftyp' : [0x1a, 0x45, 0xdf, 0xa3].every((b, i) => head[i] === b);
	return real ? '' : `This does not look like a real ${format} file.`;
}

/** The film's running time, or null when this browser cannot read the file. */
export function minutesOf(file: File): Promise<number | null> {
	return new Promise((resolve) => {
		const video = document.createElement('video');
		const url = URL.createObjectURL(file);
		const done = () => {
			clearTimeout(timer);
			resolve(Number.isFinite(video.duration) ? Math.max(1, Math.round(video.duration / 60)) : null);
			video.removeAttribute('src');
			URL.revokeObjectURL(url);
		};
		const timer = setTimeout(done, 5000);
		video.preload = 'metadata';
		video.onloadedmetadata = video.onerror = done;
		video.src = url;
	});
}

export function formatOf(name: string): MediaFormat | undefined {
	return /\.mp4$/i.test(name) ? 'MP4' : /\.mkv$/i.test(name) ? 'MKV' : undefined;
}

/** Sends a film's file, replacing any earlier one. Progress runs from 0 to 1. */
export function uploadFile(movieId: string, file: File, onprogress: (part: number) => void, signal: AbortSignal): Promise<MovieDetail> {
	const problem = (e: unknown) => {
		if (!(e instanceof ApiError)) return e;
		if (e.code === 'offline') return new ApiError(0, 'offline', 'The connection was lost during the upload.');
		// Our own server sets no such limit; a tunnel in front of it does.
		if (e.status === 413) return new ApiError(413, 'too_large', 'This address does not accept files this large. Upload from the home network address.');
		return e;
	};
	return send<MovieDetail>('PUT', `/admin/movies/${encodeURIComponent(movieId)}/file`, { filename: file.name }, file, onprogress, signal).catch((e) => {
		throw problem(e);
	});
}
