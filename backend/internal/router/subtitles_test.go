package router_test

import (
	"context"
	"strings"
	"testing"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

const srt = "1\n00:00:01,000 --> 00:00:02,500\n<i>Halo</i>\n"

// onlineSubtitles knows one film, tt0079944.
type onlineSubtitles struct{}

func (onlineSubtitles) Film(_ context.Context, title string, year int) (model.FilmMatch, error) {
	if title == "Stalker" && year == 1979 {
		return model.FilmMatch{IMDbID: "tt0079944", Title: title, Year: year}, nil
	}
	return model.FilmMatch{}, repository.ErrNotFound
}

func (onlineSubtitles) Search(_ context.Context, id string) ([]model.OnlineSubtitle, error) {
	if id != "tt0079944" {
		return nil, repository.ErrSubtitlesUnavailable
	}
	return []model.OnlineSubtitle{{ID: "1", Language: "id", Release: "Other"}, {ID: "2", Language: "id", Release: "Stalker.1979"}}, nil
}

func (onlineSubtitles) Download(_ context.Context, _, id string) (model.OnlineSubtitle, []byte, error) {
	if id == "3" {
		return model.OnlineSubtitle{Language: "id"}, []byte("<html>gone</html>"), nil
	}
	return model.OnlineSubtitle{ID: id, Language: "id", Release: "Stalker.1979"}, []byte(srt), nil
}

type track struct{ ID, Label, Language string }

func (a *api) tracks(movieID string) (stored []track) {
	a.t.Helper()
	for _, x := range into[struct{ Subtitles []track }](a.t, a.want(200, "GET", "/api/v1/movies/"+movieID+"/playback", "")).Subtitles {
		if x.Language != "" {
			stored = append(stored, x)
		}
	}
	return stored
}

func TestSubtitles(t *testing.T) {
	a := newAPI(t)
	admin, public := "/api/v1/admin/movies/stalker-1979/subtitles", "/api/v1/movies/stalker-1979/subtitles/"
	up := into[model.Subtitle](t, a.want(201, "POST", admin+"?filename=stalker.srt&language=ind", srt))
	if up.Language != "id" || up.Filename != "stalker.srt" {
		t.Fatalf("%+v", up)
	}
	_, viewer := a.viewer("viewer")
	cues := into[[]model.Cue](t, a.want(200, "GET", public+up.ID, "", "Cookie", as(viewer)))
	if len(cues) != 1 || cues[0] != (model.Cue{Start: 1, End: 2.5, Text: "Halo"}) {
		t.Errorf("%+v", cues)
	}
	a.want(401, "GET", public+up.ID, "", "Cookie", "")
	a.want(403, "POST", admin+"?filename=x.srt&language=id", srt, "Cookie", as(viewer))
	a.want(404, "GET", "/api/v1/movies/metropolis-1927/subtitles/"+up.ID, "")

	found := into[model.SubtitleSearch](t, a.want(200, "GET", admin+"/search", ""))
	if found.Film == nil || found.Film.IMDbID != "tt0079944" || len(found.Results) != 2 {
		t.Fatalf("%+v", found)
	}
	a.want(201, "POST", admin+"/online", `{"imdbId":"tt0079944","id":"2"}`)
	a.want(409, "POST", admin+"/online", `{"imdbId":"tt0079944","id":"2"}`)
	if got := a.tracks("stalker-1979"); len(got) != 2 || got[0].Label != "Indonesian" || got[1].Label != "Indonesian 2" {
		t.Errorf("%+v", got)
	}
	a.want(204, "DELETE", admin+"/"+up.ID, "")
	a.want(404, "DELETE", admin+"/"+up.ID, "")
	left := into[[]model.SubtitleEntry](t, a.want(200, "GET", admin, ""))
	if len(left) != 1 || left[0].OnlineID != "2" {
		t.Fatalf("%+v", left)
	}
	a.want(204, "DELETE", "/api/v1/admin/movies/stalker-1979", "")
	a.want(404, "GET", public+left[0].ID, "")
}

func TestSubtitleRejections(t *testing.T) {
	a := newAPI(t)
	base := "/api/v1/admin/movies/stalker-1979/subtitles"
	a.want(422, "POST", base+"?filename=x.ass&language=id", srt)
	a.want(422, "POST", base+"?filename=x.srt&language=", srt)
	a.want(422, "POST", base+"?filename=..%2Fx.srt&language=id", srt)
	a.want(422, "POST", base+"?filename=x.srt&language=id", "hello")
	a.want(400, "POST", base+"?filename=x.srt&language=id", srt+strings.Repeat("x", 5<<20))
	a.want(404, "POST", "/api/v1/admin/movies/nope/subtitles?filename=x.srt&language=id", srt)
	a.want(404, "GET", "/api/v1/admin/movies/nope/subtitles", "")
	a.want(422, "GET", base+"/search?imdb=hello", "")
	a.want(502, "GET", base+"/search?imdb=https://www.imdb.com/title/tt1234567/", "")
	a.want(422, "POST", base+"/online", `{"imdbId":"../x","id":"2"}`)
	a.want(422, "POST", base+"/online", `{"imdbId":"tt0079944","id":"3"}`)
	if r := into[model.SubtitleSearch](t, a.want(200, "GET", "/api/v1/admin/movies/metropolis-1927/subtitles/search", "")); r.Film != nil {
		t.Errorf("%+v", r)
	}
}
