// Package wikipedia looks films up in Wikipedia (summary and poster) and Wikidata
// (people, genres, dates). Both are free and need no account or key.
package wikipedia

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

const (
	maxResults  = 6
	maxCast     = 8
	maxGenres   = 6 // as many as a film may have here
	maxOverview = 700
	idsPerCall  = 50 // Wikidata's limit
)

// Client's addresses can be changed for tests.
type Client struct {
	Articles, Facts string
	http            *http.Client
}

func New() *Client {
	return &Client{Articles: "https://en.wikipedia.org/w/api.php", Facts: "https://www.wikidata.org/w/api.php", http: &http.Client{Timeout: 10 * time.Second}}
}

type article struct {
	Index     int
	Title     string
	Extract   string
	Pageprops struct {
		Item string `json:"wikibase_item"`
	}
	Original, Thumbnail struct {
		Source string
		Width  int
	}
}

type entity struct {
	Labels map[string]struct{ Value string }
	Claims map[string][]claim
}

type claim struct {
	Rank     string
	Mainsnak struct {
		Datavalue struct{ Value json.RawMessage }
	}
}

// Properties and items on Wikidata.
const (
	instanceOf, director, cast, genre = "P31", "P57", "P161", "P136"
	duration, published, title, score = "P2047", "P577", "P1476", "P444"
	aFilm                             = "Q11424"
)

var (
	trailingYear = regexp.MustCompile(`^(.+?)[\s(\[]+((?:18|19|20)\d\d)[)\]]?$`)
	suffix       = regexp.MustCompile(`\s*\([^)]*\)$`) // "Heat (1995 film)"
	kind         = regexp.MustCompile(`\b(?:is|was) an? ([^.]*?)\bfilm\b`)
	year         = regexp.MustCompile(`\b(?:18|19|20)\d\d\b`)
	outOfTen     = regexp.MustCompile(`^(\d+(?:\.\d+)?)/(10|100)$`)
)

// Search finds films by title, best match first. A year at the end of the query
// favours films from that year.
func (c *Client) Search(ctx context.Context, query string) ([]model.MetadataResult, error) {
	query = strings.TrimSpace(query)
	name, wanted := query, 0
	if m := trailingYear.FindStringSubmatch(query); m != nil {
		name = m[1]
		wanted, _ = strconv.Atoi(m[2])
	}
	found, err := c.films(ctx, query)
	if err == nil && len(found) == 0 && name != query {
		found, err = c.films(ctx, name) // the year may be wrong
	}
	if err != nil {
		return nil, err
	}
	rank := func(r model.MetadataResult) (n int) {
		switch plain(r.Title) {
		case plain(query): // the year belongs to the title, as in "Blade Runner 2049"
			n = 4
		case plain(name):
			n = 2
		}
		if wanted != 0 && r.ReleaseYear == wanted {
			n += 2
		}
		return n
	}
	slices.SortStableFunc(found, func(a, b model.MetadataResult) int { return cmp.Compare(rank(b), rank(a)) })
	return found[:min(len(found), maxResults)], nil
}

// plain reduces a title to lower-case letters and digits.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func (c *Client) films(ctx context.Context, query string) ([]model.MetadataResult, error) {
	var pages struct {
		Query struct{ Pages []article }
	}
	err := c.get(ctx, c.Articles, url.Values{"action": {"query"}, "generator": {"search"}, "gsrsearch": {query + " film"}, "gsrlimit": {"12"},
		"prop": {"pageprops|pageimages|extracts"}, "ppprop": {"wikibase_item"}, "piprop": {"thumbnail|original"}, "pithumbsize": {"500"}, "pilicense": {"any"},
		"exintro": {"1"}, "explaintext": {"1"}, "exlimit": {"max"}}, &pages)
	if err != nil {
		return nil, err
	}
	articles := pages.Query.Pages
	slices.SortFunc(articles, func(a, b article) int { return a.Index - b.Index })
	var ids []string
	for _, a := range articles {
		if a.Pageprops.Item != "" {
			ids = append(ids, a.Pageprops.Item)
		}
	}
	facts, err := c.entities(ctx, ids, "claims")
	if err != nil {
		return nil, err
	}
	// The search also returns novels, soundtracks and people.
	articles = slices.DeleteFunc(articles, func(a article) bool {
		e := facts[a.Pageprops.Item]
		return len(e.Claims[director]) == 0 && !slices.Contains(e.items(instanceOf), aFilm)
	})

	// People and genres are only references, so fetch their names.
	ids = nil
	for _, a := range articles {
		e := facts[a.Pageprops.Item]
		ids = slices.Concat(ids, e.items(director), first(e.items(cast), maxCast), e.items(genre))
	}
	slices.Sort(ids)
	names, err := c.entities(ctx, slices.Compact(ids), "labels")
	if err != nil {
		return nil, err
	}
	out := []model.MetadataResult{}
	for _, a := range articles {
		// Without a year it is a film series or a television show.
		if r := describe(a, facts[a.Pageprops.Item], names); r.ReleaseYear != 0 {
			out = append(out, r)
		}
	}
	return out, nil
}

func describe(a article, e entity, names map[string]entity) model.MetadataResult {
	named := func(ids []string) []string {
		out := []string{}
		for _, id := range ids {
			if n := names[id].Labels["en"].Value; n != "" {
				out = append(out, strings.ReplaceAll(n, ",", "")) // the form separates names with commas
			}
		}
		return out
	}
	r := model.MetadataResult{Title: suffix.ReplaceAllString(a.Title, ""), Overview: summary(a.Extract), Runtime: e.minutes(), Rating: e.rating(),
		Director: strings.Join(named(e.items(director)), ", "), Cast: named(first(e.items(cast), maxCast))}
	r.ExternalID, _ = strconv.Atoi(strings.TrimPrefix(a.Pageprops.Item, "Q"))

	// The opening sentence, "Heat is a 1995 American crime film", is the best guide to
	// the year: Wikidata mixes in festival and foreign dates.
	opening := ""
	if m := kind.FindStringSubmatch(a.Extract); m != nil {
		opening = m[1]
	}
	if r.ReleaseYear, _ = strconv.Atoi(year.FindString(opening)); r.ReleaseYear == 0 {
		r.ReleaseYear = e.firstYear()
	}
	r.Genres = genres(opening + " " + strings.Join(named(e.items(genre)), " "))

	r.OriginalTitle = r.Title
	for _, c := range e.best(title) {
		var v struct{ Text string }
		if json.Unmarshal(c.Mainsnak.Datavalue.Value, &v) == nil && v.Text != "" {
			r.OriginalTitle = v.Text
			break
		}
	}
	image := a.Original
	if image.Width > 1000 && a.Thumbnail.Source != "" {
		image = a.Thumbnail
	}
	r.PosterURL, _, _ = strings.Cut(image.Source, "?") // drops tracking parameters
	return r
}

// summary keeps whole sentences from the first paragraph.
func summary(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if len(s) <= maxOverview {
		return s
	}
	cut := strings.ToValidUTF8(s[:maxOverview], "")
	if i := strings.LastIndex(cut, ". "); i > 0 {
		return cut[:i+1]
	}
	return cut + "…"
}

var genreWords = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"Action", word("action")}, {"Adventure", word("adventure")}, {"Animation", word("animated|animation|anime")}, {"Comedy", word("comedy|comedy-drama|comedic")},
	{"Crime", word("crime|gangster|heist")}, {"Documentary", word("documentary")}, {"Drama", word("drama|melodrama")}, {"Family", word("family|children's")},
	{"Fantasy", word("fantasy")}, {"Horror", word("horror|slasher")}, {"Musical", word("musical")}, {"Mystery", word("mystery")}, {"Romance", word("romance|romantic")},
	{"Science Fiction", word("science fiction|sci-fi")}, {"Thriller", word("thriller")}, {"War", word("war")}, {"Western", word("western")},
}

func word(p string) *regexp.Regexp { return regexp.MustCompile(`(?i)\b(?:` + p + `)\b`) }

// genres turns phrases such as "romantic comedy film" into the archive's genres.
func genres(text string) []string {
	out := []string{}
	for _, g := range genreWords {
		if g.pattern.MatchString(text) {
			out = append(out, g.name)
		}
	}
	return first(out, maxGenres)
}

func first[T any](s []T, n int) []T { return s[:min(len(s), n)] }

// ---- Wikidata statements ----

// best returns the preferred statements if there are any, or else the ordinary ones.
func (e entity) best(property string) []claim {
	var preferred, normal []claim
	for _, c := range e.Claims[property] {
		switch c.Rank {
		case "preferred":
			preferred = append(preferred, c)
		case "normal":
			normal = append(normal, c)
		}
	}
	if len(preferred) > 0 {
		return preferred
	}
	return normal
}

func (e entity) items(property string) []string {
	var ids []string
	for _, c := range e.best(property) {
		var v struct{ ID string }
		if json.Unmarshal(c.Mainsnak.Datavalue.Value, &v) == nil && v.ID != "" {
			ids = append(ids, v.ID)
		}
	}
	return ids
}

func (e entity) minutes() int {
	for _, c := range e.best(duration) {
		var v struct{ Amount, Unit string }
		if json.Unmarshal(c.Mainsnak.Datavalue.Value, &v) != nil {
			continue
		}
		n, _ := strconv.ParseFloat(v.Amount, 64)
		switch v.Unit[strings.LastIndex(v.Unit, "/")+1:] {
		case "Q7727":
			return int(n + 0.5)
		case "Q25235": // hours
			return int(n*60 + 0.5)
		case "Q11574": // seconds
			return int(n/60 + 0.5)
		}
	}
	return 0
}

func (e entity) firstYear() (earliest int) {
	for _, c := range e.best(published) {
		var v struct{ Time string }
		if json.Unmarshal(c.Mainsnak.Datavalue.Value, &v) != nil || len(v.Time) < 5 {
			continue
		}
		if y, _ := strconv.Atoi(v.Time[1:5]); y > 0 && (earliest == 0 || y < earliest) {
			earliest = y
		}
	}
	return earliest
}

// rating is the critics' average, out of 10, or 0 when none is recorded.
func (e entity) rating() float64 {
	best := 0.0
	for _, c := range e.best(score) {
		var v string
		if json.Unmarshal(c.Mainsnak.Datavalue.Value, &v) != nil {
			continue
		}
		m := outOfTen.FindStringSubmatch(v)
		if m == nil {
			continue
		}
		n, _ := strconv.ParseFloat(m[1], 64)
		if m[2] == "10" && n <= 10 {
			return n
		}
		if m[2] == "100" && n <= 100 {
			best = n / 10
		}
	}
	return best
}

func (c *Client) entities(ctx context.Context, ids []string, props string) (map[string]entity, error) {
	all := map[string]entity{}
	for batch := range slices.Chunk(ids, idsPerCall) {
		var body struct{ Entities map[string]entity }
		err := c.get(ctx, c.Facts, url.Values{"action": {"wbgetentities"}, "ids": {strings.Join(batch, "|")}, "props": {props}, "languages": {"en"}, "languagefallback": {"1"}}, &body)
		if err != nil {
			return nil, err
		}
		for id, e := range body.Entities {
			all[id] = e
		}
	}
	return all, nil
}

func (c *Client) get(ctx context.Context, address string, q url.Values, into any) error {
	q.Set("format", "json")
	q.Set("formatversion", "2")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Cinematheque/1.0 (self-hosted film library)") // Wikimedia refuses anonymous clients
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", repository.ErrLookupUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %s replied %s", repository.ErrLookupUnavailable, req.URL.Host, res.Status)
	}
	var problem struct{ Error struct{ Info string } }
	var raw json.RawMessage
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return fmt.Errorf("%w: %w", repository.ErrLookupUnavailable, err)
	}
	if json.Unmarshal(raw, &problem) == nil && problem.Error.Info != "" {
		return fmt.Errorf("%w: %s", repository.ErrLookupUnavailable, problem.Error.Info)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%w: %w", repository.ErrLookupUnavailable, err)
	}
	return nil
}
