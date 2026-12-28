package mock

import (
	"fmt"
	"time"

	"cinematheque/internal/model"
)

// film is a compact seed row; seed() expands it into a Movie and its MediaFile.
type film struct {
	id, title, original, director string
	year, runtime                 int
	rating                        float64
	genres, cast                  []string
	overview                      string
	addedDaysAgo, plays           int
	format, resolution            string
	video, audio                  string
	gigabytes                     float64
	status                        model.MediaStatus
}

const ready = model.MediaReady

var films = []film{
	{"metropolis-1927", "Metropolis", "Metropolis", "Fritz Lang", 1927, 153, 8.3, []string{"Science Fiction", "Drama"},
		[]string{"Brigitte Helm", "Alfred Abel", "Gustav Fröhlich", "Rudolf Klein-Rogge"},
		"In a towering city of the future, the planners live in light while the workers keep its machines running far below. When the master's son follows a young prophet underground, an inventor builds a machine in her likeness to turn the workers against themselves.",
		2, 41, "MKV", "1920×1080", "H.264", "FLAC 2.0", 18.6, ready},
	{"in-the-mood-for-love-2000", "In the Mood for Love", "花樣年華", "Wong Kar-wai", 2000, 98, 8.1, []string{"Drama", "Romance"},
		[]string{"Tony Leung Chiu-wai", "Maggie Cheung", "Rebecca Pan", "Siu Ping-lam"},
		"Hong Kong, 1962. Two neighbours in a crowded apartment house discover that their spouses are having an affair. Drawn together by the hurt, they resolve not to become like them, and fall in love anyway.",
		3, 58, "MKV", "3840×2160", "HEVC", "DTS-HD MA 5.1", 52.4, ready},
	{"tiga-dara-1956", "Tiga Dara", "Tiga Dara", "Usmar Ismail", 1956, 116, 7.6, []string{"Musical", "Comedy", "Romance"},
		[]string{"Chitra Dewi", "Mieke Wijaya", "Indriati Iskak", "Rendra Karno"},
		"Three sisters share a house in Jakarta with their widowed father and a grandmother determined to see the eldest married first. Then a young man on a scooter knocks her down, and all three sisters take an interest.",
		5, 36, "MKV", "3840×2160", "HEVC", "FLAC 2.0", 44.1, ready},
	{"the-third-man-1949", "The Third Man", "The Third Man", "Carol Reed", 1949, 104, 8.1, []string{"Mystery", "Thriller"},
		[]string{"Joseph Cotten", "Alida Valli", "Orson Welles", "Trevor Howard"},
		"A writer of cheap westerns arrives in occupied Vienna to take a job with an old friend, only to be told he has just missed the funeral. The witnesses disagree about how many men carried the body.",
		8, 47, "MKV", "1920×1080", "H.264", "FLAC 1.0", 21.3, ready},
	{"a-trip-to-the-moon-1902", "A Trip to the Moon", "Le Voyage dans la Lune", "Georges Méliès", 1902, 15, 8.1, []string{"Science Fiction", "Fantasy"},
		[]string{"Georges Méliès", "Bleuette Bernon", "François Lallement", "Henri Delannoy"},
		"A society of astronomers has itself fired at the Moon from an enormous cannon. The landing is direct, the inhabitants are unwelcoming, and the way home is straight down.",
		11, 29, "MP4", "1440×1080", "H.264", "AAC 2.0", 1.4, ready},
	{"seven-samurai-1954", "Seven Samurai", "七人の侍", "Akira Kurosawa", 1954, 207, 8.6, []string{"Action", "Drama"},
		[]string{"Toshirō Mifune", "Takashi Shimura", "Keiko Tsushima", "Isao Kimura"},
		"A farming village learns that bandits will return for its harvest. With nothing to offer but rice, the farmers go looking for masterless samurai hungry enough to defend them.",
		14, 73, "MKV", "1920×1080", "H.264", "FLAC 1.0", 36.8, ready},
	{"paris-texas-1984", "Paris, Texas", "Paris, Texas", "Wim Wenders", 1984, 145, 8.1, []string{"Drama"},
		[]string{"Harry Dean Stanton", "Nastassja Kinski", "Dean Stockwell", "Hunter Carson"},
		"A man walks out of the desert after four years without a word to say for himself. His brother drives him home to Los Angeles, where a son who barely remembers him is waiting.",
		19, 44, "MKV", "3840×2160", "HEVC", "DTS-HD MA 5.1", 61.7, ready},
	{"vertigo-1958", "Vertigo", "Vertigo", "Alfred Hitchcock", 1958, 128, 8.2, []string{"Mystery", "Thriller", "Romance"},
		[]string{"James Stewart", "Kim Novak", "Barbara Bel Geddes", "Tom Helmore"},
		"A San Francisco detective, retired because of his fear of heights, is hired to follow a friend's wife who seems possessed by the past. He falls for her, and then he loses her for the first time.",
		24, 66, "MKV", "3840×2160", "HEVC", "DTS:X", 58.2, ready},
	{"the-red-balloon-1956", "The Red Balloon", "Le Ballon rouge", "Albert Lamorisse", 1956, 34, 8.1, []string{"Fantasy", "Family"},
		[]string{"Pascal Lamorisse", "Georges Sellier"},
		"On his way to school in Ménilmontant, a boy unties a red balloon from a lamp post. It follows him through the grey streets of Paris like a loyal dog, to the envy of every other child.",
		29, 33, "MP4", "1920×1080", "H.264", "AAC 2.0", 3.9, ready},
	{"casablanca-1942", "Casablanca", "Casablanca", "Michael Curtiz", 1942, 102, 8.5, []string{"Drama", "Romance"},
		[]string{"Humphrey Bogart", "Ingrid Bergman", "Paul Henreid", "Claude Rains"},
		"Everybody comes to Rick's: refugees, thieves, officers and gamblers, all waiting on a plane out. Then the one woman he meant to forget walks in with her husband, and he is holding the only two exit papers in town.",
		33, 81, "MKV", "3840×2160", "HEVC", "DTS-HD MA 1.0", 47.5, ready},
	{"stalker-1979", "Stalker", "Сталкер", "Andrei Tarkovsky", 1979, 162, 8.1, []string{"Science Fiction", "Drama"},
		[]string{"Alexander Kaidanovsky", "Anatoly Solonitsyn", "Nikolai Grinko", "Alisa Freindlich"},
		"A guide leads a writer and a professor past the guards and into the Zone, a sealed landscape where the ordinary rules have lapsed. At its centre is a room said to grant a visitor's deepest wish.",
		38, 39, "MKV", "1920×1080", "H.264", "FLAC 1.0", 33.0, ready},
	{"some-like-it-hot-1959", "Some Like It Hot", "Some Like It Hot", "Billy Wilder", 1959, 121, 8.2, []string{"Comedy", "Romance"},
		[]string{"Marilyn Monroe", "Tony Curtis", "Jack Lemmon", "George Raft"},
		"Two broke musicians witness a gangland killing in Chicago and leave town in the only band that is hiring: an all-girl orchestra bound for Florida. The disguises hold up better than their resolve.",
		44, 52, "MKV", "1920×1080", "H.264", "AC-3 5.1", 24.9, ready},
	{"the-seventh-seal-1957", "The Seventh Seal", "Det sjunde inseglet", "Ingmar Bergman", 1957, 96, 8.1, []string{"Drama", "Fantasy"},
		[]string{"Max von Sydow", "Gunnar Björnstrand", "Bengt Ekerot", "Bibi Andersson"},
		"A knight returns from the Crusades to a country emptied by plague and finds Death waiting for him on the beach. He proposes a game of chess, and plays for time.",
		52, 48, "MKV", "1920×1080", "H.264", "FLAC 1.0", 22.7, ready},
	{"2001-a-space-odyssey-1968", "2001: A Space Odyssey", "2001: A Space Odyssey", "Stanley Kubrick", 1968, 149, 8.3, []string{"Science Fiction"},
		[]string{"Keir Dullea", "Gary Lockwood", "William Sylvester", "Douglas Rain"},
		"A black slab is found buried on the Moon, where someone left it four million years ago. A ship is sent towards Jupiter to follow its signal, with two men awake and a computer that has never made a mistake.",
		61, 77, "MKV", "3840×2160", "HEVC", "DTS-HD MA 5.1", 71.3, ready},
	{"tokyo-story-1953", "Tokyo Story", "東京物語", "Yasujirō Ozu", 1953, 136, 8.1, []string{"Drama", "Family"},
		[]string{"Chishū Ryū", "Chieko Higashiyama", "Setsuko Hara", "Haruko Sugimura"},
		"An elderly couple travel from Onomichi to visit their grown children in Tokyo, who are busy. Only their widowed daughter-in-law finds the time to show them the city.",
		70, 35, "MKV", "1920×1080", "H.264", "FLAC 1.0", 29.4, ready},
	{"breathless-1960", "Breathless", "À bout de souffle", "Jean-Luc Godard", 1960, 90, 7.7, []string{"Crime", "Drama"},
		[]string{"Jean-Paul Belmondo", "Jean Seberg", "Daniel Boulanger", "Jean-Pierre Melville"},
		"A small-time thief who has practised his Bogart steals a car, shoots a policeman and heads for Paris. There he tries to collect a debt and to talk an American student into running away with him.",
		83, 42, "MKV", "3840×2160", "HEVC", "FLAC 1.0", 49.9, ready},
	{"modern-times-1936", "Modern Times", "Modern Times", "Charles Chaplin", 1936, 87, 8.5, []string{"Comedy", "Drama"},
		[]string{"Charles Chaplin", "Paulette Goddard", "Henry Bergman", "Tiny Sandford"},
		"A factory hand tightens bolts until he cannot stop, and is swallowed by the machinery. Out of work and in and out of jail, he meets a young woman on the run and looks for a place for two.",
		97, 55, "MP4", "1440×1080", "H.264", "AAC 2.0", 7.8, model.MediaProcessing},
	{"nosferatu-1922", "Nosferatu", "Nosferatu, eine Symphonie des Grauens", "F. W. Murnau", 1922, 94, 7.8, []string{"Horror", "Fantasy"},
		[]string{"Max Schreck", "Gustav von Wangenheim", "Greta Schröder", "Alexander Granach"},
		"A young clerk crosses the mountains to sell a house to a reclusive count. The count admires a portrait of the clerk's wife, signs at once, and sets sail with his coffins full of earth.",
		112, 31, "MKV", "1440×1080", "H.264", "FLAC 2.0", 16.2, model.MediaFailed},
}

// FirstUserID owns the sample lists and progress. It is the first administrator's ID.
const FirstUserID = "user-1"

const featuredID = "metropolis-1927"

func artwork(kind, id string) string { return fmt.Sprintf("/assets/%s/%s.webp", kind, id) }

func (s *Store) seed(now time.Time) {
	ago := func(days, hours int) time.Time {
		return now.Add(-time.Duration(days*24+hours) * time.Hour).UTC().Truncate(time.Second)
	}

	for i, f := range films {
		s.movies = append(s.movies, model.Movie{
			ID: f.id, Title: f.title, OriginalTitle: f.original, Overview: f.overview, ReleaseYear: f.year, Runtime: f.runtime,
			Genres: f.genres, Director: f.director, Cast: f.cast, Rating: f.rating, PosterURL: artwork("posters", f.id),
			BackdropURL: artwork("backdrops", f.id), AddedAt: ago(f.addedDaysAgo, 3), Featured: f.id == featuredID, PlayCount: f.plays,
		})
		ext := map[string]string{"MKV": "mkv", "MP4": "mp4"}[f.format]
		s.media = append(s.media, model.MediaFile{
			ID: fmt.Sprintf("media-%02d", i+1), MovieID: f.id, Filename: f.id + "." + ext, Format: f.format, Resolution: f.resolution,
			VideoCodec: f.video, AudioCodec: f.audio, FileSize: int64(f.gigabytes * 1e9),
			StoragePath: fmt.Sprintf("/srv/cinematheque/films/%d/%s.%s", f.year, f.id, ext), Status: f.status,
		})
	}

	for i, w := range []struct {
		user, movie string
		days        int
	}{
		{FirstUserID, "tokyo-story-1953", 1}, {FirstUserID, "paris-texas-1984", 4}, {FirstUserID, "the-red-balloon-1956", 9}, {FirstUserID, "breathless-1960", 15},
	} {
		s.watchlist = append(s.watchlist, model.WatchlistItem{ID: fmt.Sprintf("wl-%d", i+1), UserID: w.user, MovieID: w.movie, AddedAt: ago(w.days, 1)})
	}

	for i, p := range []struct {
		user, movie string
		fraction    float64
		days, hours int
	}{
		{FirstUserID, "seven-samurai-1954", 0.46, 0, 14}, {FirstUserID, "vertigo-1958", 0.71, 1, 2}, {FirstUserID, "stalker-1979", 0.18, 3, 0},
		{FirstUserID, "casablanca-1942", 1, 5, 0}, {FirstUserID, "the-third-man-1949", 0.98, 8, 0}, {FirstUserID, "a-trip-to-the-moon-1902", 1, 10, 0}, {FirstUserID, "some-like-it-hot-1959", 1, 16, 0},
	} {
		m := s.movies[s.movieIndex(p.movie)]
		length := float64(m.Runtime * 60)
		s.progress = append(s.progress, model.WatchProgress{ID: fmt.Sprintf("wp-%d", i+1), UserID: p.user, MovieID: p.movie,
			CurrentPosition: float64(int(length * p.fraction)), Duration: length, LastWatchedAt: ago(p.days, p.hours)})
	}

	s.activity = []model.Activity{
		{ID: "act-1", Kind: "watched", Message: "Started watching Seven Samurai", Actor: "Herbst", At: ago(0, 15)},
		{ID: "act-2", Kind: "added", Message: "Added Metropolis (1927)", Actor: "Herbst", At: ago(2, 3)},
		{ID: "act-3", Kind: "added", Message: "Added In the Mood for Love (2000)", Actor: "Herbst", At: ago(3, 3)},
		{ID: "act-4", Kind: "system", Message: "Processing failed for nosferatu-1922.mkv", Actor: "System", At: ago(4, 6)},
		{ID: "act-5", Kind: "added", Message: "Added Tiga Dara (1956)", Actor: "Herbst", At: ago(5, 3)},
		{ID: "act-6", Kind: "edited", Message: "Edited Stalker (1979)", Actor: "Herbst", At: ago(6, 1)},
	}
}
