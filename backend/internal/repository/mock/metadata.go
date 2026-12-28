package mock

import (
	"context"
	"strings"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// Metadata imitates a TMDB search over a fixed set of results. It never uses the network.
type Metadata struct{}

func NewMetadata() repository.Metadata { return Metadata{} }

func (Metadata) Search(_ context.Context, query string) ([]model.MetadataResult, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	out := []model.MetadataResult{}
	for _, r := range catalogue {
		if strings.Contains(strings.ToLower(r.Title+"\n"+r.OriginalTitle+"\n"+r.Director), q) {
			out = append(out, r)
		}
	}
	return out, nil
}

func result(id int, slug, title, original, director string, year, runtime int, rating float64, genres, cast []string, overview string) model.MetadataResult {
	return model.MetadataResult{ExternalID: id, Title: title, OriginalTitle: original, Overview: overview, ReleaseYear: year, Runtime: runtime,
		Genres: genres, Director: director, Cast: cast, Rating: rating, PosterURL: artwork("posters", slug), BackdropURL: artwork("backdrops", slug)}
}

// The IDs are placeholders, not real TMDB identifiers.
var catalogue = []model.MetadataResult{
	result(9001, "rear-window-1954", "Rear Window", "Rear Window", "Alfred Hitchcock", 1954, 112, 8.5, []string{"Mystery", "Thriller"},
		[]string{"James Stewart", "Grace Kelly", "Thelma Ritter", "Raymond Burr"},
		"A photographer with a broken leg passes a heatwave watching his neighbours across the courtyard, and becomes convinced that one of them has murdered his wife."),
	result(9002, "rashomon-1950", "Rashomon", "羅生門", "Akira Kurosawa", 1950, 88, 8.2, []string{"Crime", "Drama", "Mystery"},
		[]string{"Toshirō Mifune", "Machiko Kyō", "Masayuki Mori", "Takashi Shimura"},
		"Sheltering from the rain under a ruined gate, three men go over the killing of a samurai. Four witnesses have described it, and no two accounts agree."),
	result(9003, "bicycle-thieves-1948", "Bicycle Thieves", "Ladri di biciclette", "Vittorio De Sica", 1948, 89, 8.3, []string{"Drama"},
		[]string{"Lamberto Maggiorani", "Enzo Staiola", "Lianella Carell"},
		"In postwar Rome a man finally finds work, on the condition that he has a bicycle. When it is stolen on his first day, he and his small son search the city for it."),
	result(9004, "m-1931", "M", "M – Eine Stadt sucht einen Mörder", "Fritz Lang", 1931, 111, 8.3, []string{"Crime", "Thriller"},
		[]string{"Peter Lorre", "Otto Wernicke", "Gustaf Gründgens", "Ellen Widmann"},
		"A child murderer has Berlin in a panic, and the police raids are bad for business. The city's criminals decide to catch him themselves."),
	result(9005, "la-strada-1954", "La Strada", "La strada", "Federico Fellini", 1954, 108, 8.0, []string{"Drama"},
		[]string{"Giulietta Masina", "Anthony Quinn", "Richard Basehart"},
		"A travelling strongman buys a young woman from her mother to assist in his act. On the road she learns to play the trumpet, and meets a tightrope walker who treats her kindly."),
	result(9006, "ikiru-1952", "Ikiru", "生きる", "Akira Kurosawa", 1952, 143, 8.3, []string{"Drama"},
		[]string{"Takashi Shimura", "Shin'ichi Himori", "Haruo Tanaka", "Miki Odagiri"},
		"A city official who has stamped papers for thirty years learns that he has months to live. He goes looking for one thing worth finishing."),
	result(9007, "sunset-boulevard-1950", "Sunset Boulevard", "Sunset Boulevard", "Billy Wilder", 1950, 110, 8.4, []string{"Drama", "Thriller"},
		[]string{"Gloria Swanson", "William Holden", "Erich von Stroheim", "Nancy Olson"},
		"A screenwriter dodging his creditors turns into the drive of a decaying mansion. Its owner, a forgotten star of the silent screen, has a script for him to fix."),
	result(9008, "the-wages-of-fear-1953", "The Wages of Fear", "Le Salaire de la peur", "Henri-Georges Clouzot", 1953, 153, 8.1, []string{"Adventure", "Thriller"},
		[]string{"Yves Montand", "Charles Vanel", "Folco Lulli", "Peter van Eyck"},
		"Four stranded men are paid to drive two trucks of nitroglycerine over three hundred miles of mountain road. One bump would be enough."),
}
