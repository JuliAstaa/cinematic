export function runtime(minutes: number) {
	const h = Math.floor(minutes / 60);
	const m = minutes % 60;
	return h ? (m ? `${h} hr ${m} min` : `${h} hr`) : `${m} min`;
}

/** 5025 becomes "1:23:45". */
export function timecode(seconds: number) {
	const s = Math.max(0, Math.floor(seconds));
	const mm = Math.floor(s / 60) % 60;
	const ss = String(s % 60).padStart(2, '0');
	const h = Math.floor(s / 3600);
	return h ? `${h}:${String(mm).padStart(2, '0')}:${ss}` : `${mm}:${ss}`;
}

export function fileSize(bytes: number) {
	if (bytes >= 1e12) return `${(bytes / 1e12).toFixed(2)} TB`;
	if (bytes >= 1e9) return `${(bytes / 1e9).toFixed(1)} GB`;
	return `${Math.max(1, Math.round(bytes / 1e6))} MB`;
}

const day = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'long', year: 'numeric' });
export const date = (iso: string) => day.format(new Date(iso));

const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });
export function ago(iso: string) {
	const minutes = Math.round((new Date(iso).getTime() - Date.now()) / 60_000);
	if (minutes > -1) return 'just now';
	if (minutes > -60) return relative.format(minutes, 'minute');
	if (minutes > -60 * 24) return relative.format(Math.round(minutes / 60), 'hour');
	if (minutes > -60 * 24 * 30) return relative.format(Math.round(minutes / 1440), 'day');
	return date(iso);
}

export const plural = (n: number, one: string, many = `${one}s`) => `${n.toLocaleString('en')} ${n === 1 ? one : many}`;
