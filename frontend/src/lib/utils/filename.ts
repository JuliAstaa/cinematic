const NOISE = /\b(2160p|1080p|720p|480p|4k|uhd|hdr|blu-?ray|b[dr]rip|web-?(dl|rip)?|hd(rip|tv)|dvd(rip)?|x26[45]|h ?26[45]|hevc|remux|extended|unrated|proper|repack)\b.*$/i;

/** "Diary.of.a.Wimpy.Kid.2010.1080p.BluRay.mp4" becomes "Diary of a Wimpy Kid 2010". */
export function titleFromFilename(name: string): string {
	const words = name.replace(/\.[^.]+$/, '').replace(/\[[^\]]*\]/g, ' ').replace(/[._]+/g, ' ').replace(/[()]/g, ' ').replace(/\s+/g, ' ').trim();
	// Whatever follows the last year is about the file. A leading year is a title, as in "2012".
	const dated = /^(.+\b(?:18|19|20)\d\d)\b(?!p)/.exec(words)?.[1];
	return (dated ?? words).replace(NOISE, '').replace(/[\s-]+$/, '').trim() || words;
}
