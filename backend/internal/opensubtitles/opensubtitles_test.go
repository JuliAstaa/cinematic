package opensubtitles

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cinematheque/internal/repository"
)

func serve(t *testing.T, h http.HandlerFunc) *Client {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New()
	c.Films, c.Subtitles = srv.URL, srv.URL
	c.Trusted = func(u *url.URL) bool { return "http://"+u.Host == srv.URL }
	return c
}

func TestFilm(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"metas":[{"id":"tt1","name":"The Rainbow Troops","releaseInfo":"2008"},{"id":"tt2","name":"Heat","releaseInfo":"1995"},{"id":"tt3","name":"Other","releaseInfo":"1995"}]}`)
	})
	for _, f := range []struct {
		title string
		year  int
		want  string
	}{{"Laskar Pelangi", 2008, "tt1"}, {"Heat!", 1995, "tt2"}, {"Heat", 1996, "tt2"}, {"Heat", 1986, ""}, {"Nothing", 1996, ""}} {
		got, err := c.Film(t.Context(), f.title, f.year)
		if got.IMDbID != f.want || (f.want == "") != errors.Is(err, repository.ErrNotFound) {
			t.Errorf("%s %d: %+v, %v", f.title, f.year, got, err)
		}
	}
}

func TestSearchAndDownload(t *testing.T) {
	var c *Client
	c = serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/subtitles/movie/tt1196141"):
			fmt.Fprintf(w, `{"subtitles":[{"id":"7","url":"%s/file","lang":"ind","subtitleFileName":"a.srt","movieReleaseName":"Film.720p\r\nFilm.1080p"},
				{"id":"8","url":"http://192.168.1.25:9000/secret","lang":"eng","subtitleFileName":"b.srt","movieReleaseName":""},{"id":"9","url":"","lang":"??","movieReleaseName":"x"}]}`, c.Subtitles)
		case r.URL.Path == "/file":
			fmt.Fprint(w, "words")
		default:
			http.Error(w, "busy", http.StatusTooManyRequests)
		}
	})
	got, err := c.Search(t.Context(), "tt1196141")
	if err != nil || len(got) != 2 || got[0].Language != "id" || got[0].Label != "Indonesian" || got[0].Release != "Film.720p" || got[1].Release != "b.srt" {
		t.Fatalf("%+v, %v", got, err)
	}
	if s, data, err := c.Download(t.Context(), "tt1196141", "7"); err != nil || string(data) != "words" || s.Language != "id" {
		t.Errorf("%+v %q %v", s, data, err)
	}
	if _, _, err := c.Download(t.Context(), "tt1196141", "8"); !errors.Is(err, repository.ErrSubtitlesUnavailable) {
		t.Errorf("an address elsewhere should be refused: %v", err)
	}
	if _, _, err := c.Download(t.Context(), "tt1196141", "99"); !errors.Is(err, repository.ErrNotFound) {
		t.Error(err)
	}
	if _, err := c.Search(t.Context(), "tt5"); !errors.Is(err, repository.ErrSubtitlesUnavailable) {
		t.Error(err)
	}
}
