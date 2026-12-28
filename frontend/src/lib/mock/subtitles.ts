// Sample cues for the demo reel, which carries no subtitle stream of its own.
const cues: Record<string, string[]> = {
	en: ['The house lights are going down.', 'Take your seats, please.', 'This is a sample subtitle.', 'The real words will come with the real film.'],
	id: ['Lampu gedung mulai diredupkan.', 'Silakan duduk di kursi Anda.', 'Ini contoh teks terjemahan.', 'Dialog aslinya menyusul bersama filmnya.'],
	fr: ['La salle s’assombrit.', 'Prenez place, s’il vous plaît.', 'Ceci est un sous-titre d’exemple.', 'Les vrais dialogues viendront avec le vrai film.']
};

const EVERY = 6;
const SHOWN = 4;

/** The cue on screen at a given second, or an empty string between cues. */
export function sampleCue(language: string, seconds: number) {
	const lines = cues[language];
	if (!lines || seconds % EVERY >= SHOWN) return '';
	return lines[Math.floor(seconds / EVERY) % lines.length];
}
