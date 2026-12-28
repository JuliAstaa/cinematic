// Package opensubtitles finds subtitles through the public Stremio add-ons for
// OpenSubtitles and Cinemeta. They need no account or key.
package opensubtitles

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
	"cinematheque/internal/subtitle"
)

const maxReply = 5 << 20

// Client's addresses can be changed for tests.
type Client struct {
	Films, Subtitles string
	// Trusted limits where files may be fetched from, since the add-on supplies the address.
	Trusted func(*url.URL) bool
	http    *http.Client
}

func New() *Client {
	c := &Client{Films: "https://v3-cinemeta.strem.io", Subtitles: "https://opensubtitles-v3.strem.io",
		Trusted: func(u *url.URL) bool { return u.Scheme == "https" && strings.HasSuffix(u.Host, ".strem.io") }}
	c.http = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || !c.Trusted(r.URL) {
			return fmt.Errorf("refused redirect to %s", r.URL.Host)
		}
		return nil
	}}
	return c
}

// Film finds a film's IMDb number. Titles are often translated ("Laskar Pelangi" is
// listed as "The Rainbow Troops"), so the year counts for more than the name.
func (c *Client) Film(ctx context.Context, title string, year int) (model.FilmMatch, error) {
	var body struct {
		Metas []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			ReleaseInfo string `json:"releaseInfo"`
		}
	}
	if err := c.json(ctx, c.Films+"/catalog/movie/top/search="+url.PathEscape(title)+".json", &body); err != nil {
		return model.FilmMatch{}, err
	}
	best, score := model.FilmMatch{}, 0
	for _, m := range body.Metas {
		y, _ := strconv.Atoi(m.ReleaseInfo)
		same := plain(m.Name) == plain(title)
		n := 0
		switch {
		case y == year && same:
			n = 3
		case y == year:
			n = 2
		case same && (y == year-1 || y == year+1): // festival and cinema years differ
			n = 1
		}
		if n > score {
			best, score = model.FilmMatch{IMDbID: m.ID, Title: m.Name, Year: y}, n
		}
	}
	if score == 0 {
		return best, repository.ErrNotFound
	}
	return best, nil
}

func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

type entry struct {
	ID, URL, Lang, SubtitleFileName, MovieReleaseName string
}

func (c *Client) entries(ctx context.Context, imdbID string) ([]entry, error) {
	var body struct{ Subtitles []entry }
	err := c.json(ctx, c.Subtitles+"/subtitles/movie/"+url.PathEscape(imdbID)+".json", &body)
	return body.Subtitles, err
}

func (e entry) describe() model.OnlineSubtitle {
	release, _, _ := strings.Cut(strings.TrimSpace(e.MovieReleaseName), "\n") // some list several
	if release = strings.TrimSpace(release); release == "" {
		release = e.SubtitleFileName
	}
	language := subtitle.Language(e.Lang)
	return model.OnlineSubtitle{ID: e.ID, Language: language, Label: subtitle.Label(language), Release: release}
}

func (c *Client) Search(ctx context.Context, imdbID string) ([]model.OnlineSubtitle, error) {
	found, err := c.entries(ctx, imdbID)
	if err != nil {
		return nil, err
	}
	out := []model.OnlineSubtitle{}
	for _, e := range found {
		if s := e.describe(); s.Language != "" {
			out = append(out, s)
		}
	}
	return out, nil
}

// Download asks for the list again, so the browser never decides which address is fetched.
func (c *Client) Download(ctx context.Context, imdbID, id string) (model.OnlineSubtitle, []byte, error) {
	found, err := c.entries(ctx, imdbID)
	if err != nil {
		return model.OnlineSubtitle{}, nil, err
	}
	for _, e := range found {
		if e.ID != id {
			continue
		}
		u, err := url.Parse(e.URL)
		if err != nil || !c.Trusted(u) {
			return model.OnlineSubtitle{}, nil, fmt.Errorf("%w: unexpected address %q", repository.ErrSubtitlesUnavailable, e.URL)
		}
		data, err := c.get(ctx, e.URL)
		return e.describe(), data, err
	}
	return model.OnlineSubtitle{}, nil, repository.ErrNotFound
}

func (c *Client) json(ctx context.Context, address string, into any) error {
	data, err := c.get(ctx, address)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("%w: %w", repository.ErrSubtitlesUnavailable, err)
	}
	return nil
}

func (c *Client) get(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Cinematheque/1.0 (self-hosted film library)")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", repository.ErrSubtitlesUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s replied %s", repository.ErrSubtitlesUnavailable, req.URL.Host, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxReply+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", repository.ErrSubtitlesUnavailable, err)
	}
	if len(data) > maxReply {
		return nil, fmt.Errorf("%w: %s sent too much", repository.ErrSubtitlesUnavailable, req.URL.Host)
	}
	return data, nil
}

var _ repository.SubtitleSource = (*Client)(nil)
