// Mirrors backend/internal/model. Keep the two in step.

export interface Movie {
	id: string;
	title: string;
	originalTitle: string;
	overview: string;
	releaseYear: number;
	/** Minutes. */
	runtime: number;
	genres: string[];
	director: string;
	cast: string[];
	/** 0 to 10. */
	rating: number;
	posterUrl: string;
	backdropUrl: string;
	addedAt: string;
	featured: boolean;
	playCount: number;
}

export type MediaStatus = 'queued' | 'processing' | 'ready' | 'failed';
export type MediaFormat = 'MKV' | 'MP4';

export interface MediaFile {
	id: string;
	movieId: string;
	filename: string;
	format: MediaFormat;
	resolution: string;
	videoCodec: string;
	audioCodec: string;
	/** Bytes. */
	fileSize: number;
	storagePath: string;
	status: MediaStatus;
}

export interface MovieDetail extends Movie {
	media: MediaFile | null;
}
export interface MediaEntry extends MediaFile {
	movieTitle: string;
}

export interface User {
	id: string;
	username: string;
	name: string;
	email: string;
	role: 'admin' | 'viewer';
	avatar: string;
	createdAt: string;
}
export interface UserInput {
	username: string;
	name: string;
	email: string;
	password: string;
}

export interface WatchProgress {
	id: string;
	userId: string;
	movieId: string;
	/** Seconds. */
	currentPosition: number;
	/** Seconds. */
	duration: number;
	lastWatchedAt: string;
}
export interface ProgressEntry extends WatchProgress {
	completed: boolean;
	movie: Movie;
}

export interface WatchlistItem {
	id: string;
	userId: string;
	movieId: string;
	addedAt: string;
}
export interface WatchlistEntry extends WatchlistItem {
	movie: Movie;
}

export interface Genre {
	name: string;
	count: number;
}

export type MovieSort = 'added' | 'title' | 'year' | 'popular';
export interface MovieQuery {
	q?: string;
	genre?: string;
	year?: string;
	sort?: MovieSort;
	limit?: number;
	offset?: number;
}
export interface Page<T> {
	items: T[];
	total: number;
	years: number[];
}

export interface Track {
	id: string;
	label: string;
	/** Set on stored subtitles, whose text comes from the server. */
	language?: string;
}
export interface Cue {
	/** Seconds. */
	start: number;
	end: number;
	text: string;
}
export interface Subtitle {
	id: string;
	movieId: string;
	language: string;
	label: string;
	filename: string;
	/** Empty when the file was uploaded. */
	onlineId: string;
	addedAt: string;
}
export interface SubtitleSearch {
	/** Null when the film was not recognised. */
	film: { imdbId: string; title: string; year: number } | null;
	results: { id: string; language: string; label: string; release: string }[];
}
export interface Playback {
	movie: Movie;
	/** `convertedUrl` is missing when the server cannot make smaller versions. */
	source: { type: 'demo' | 'direct'; url: string; convertedUrl?: string };
	duration: number;
	resumePosition: number;
	subtitles: Track[];
	audioTracks: Track[];
	qualities: Track[];
}

export interface Activity {
	id: string;
	kind: 'added' | 'edited' | 'removed' | 'watched' | 'system';
	message: string;
	actor: string;
	at: string;
}
export interface Dashboard {
	totalMovies: number;
	totalUsers: number;
	totalRuntime: number;
	storage: { usedBytes: number; capacityBytes: number };
	mediaStatus: Record<MediaStatus, number>;
	recentMovies: MovieDetail[];
	activities: Activity[];
}

export interface MetadataResult {
	externalId: number;
	title: string;
	originalTitle: string;
	overview: string;
	releaseYear: number;
	runtime: number;
	genres: string[];
	director: string;
	cast: string[];
	rating: number;
	posterUrl: string;
	backdropUrl: string;
}

export interface MovieInput {
	title: string;
	originalTitle: string;
	overview: string;
	releaseYear: number;
	runtime: number;
	genres: string[];
	director: string;
	cast: string[];
	rating: number;
	posterUrl: string;
	backdropUrl: string;
	featured: boolean;
	media: { filename: string; format: MediaFormat; fileSize: number };
}

export interface Capabilities {
	/** Film files are stored; otherwise only their names are. */
	uploads: boolean;
	/** Lookup searches Wikipedia, and subtitles can be found online; otherwise a few sample results. */
	lookup: boolean;
}
