package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
	"cinematheque/internal/subtitle"
)

// ErrNoOnlineSubtitles means the server runs on mock data, without internet lookups.
var ErrNoOnlineSubtitles = errors.New("online subtitles are not configured")

const resultsPerLanguage = 25

var imdbID = regexp.MustCompile(`\btt\d{5,10}\b`)

// MovieSubtitles lists a film's subtitles by language. Repeated languages are numbered.
func (s *Service) MovieSubtitles(ctx context.Context, movieID string) ([]model.SubtitleEntry, error) {
	if _, err := s.Movies.Get(ctx, movieID); err != nil {
		return nil, err
	}
	found, err := s.Subtitles.List(ctx, movieID)
	if err != nil {
		return nil, err
	}
	out, seen := make([]model.SubtitleEntry, 0, len(found)), map[string]int{}
	for _, x := range found {
		e := model.SubtitleEntry{Subtitle: x, Label: subtitle.Label(x.Language)}
		if seen[x.Language]++; seen[x.Language] > 1 {
			e.Label = fmt.Sprintf("%s %d", e.Label, seen[x.Language])
		}
		out = append(out, e)
	}
	slices.SortStableFunc(out, func(a, b model.SubtitleEntry) int { return cmp.Compare(a.Label, b.Label) })
	return out, nil
}

func (s *Service) SubtitleCues(ctx context.Context, movieID, id string) ([]model.Cue, error) {
	return s.Subtitles.Cues(ctx, movieID, id)
}

func (s *Service) RemoveSubtitle(ctx context.Context, movieID, id string) error {
	return s.Subtitles.Remove(ctx, movieID, id)
}

func (s *Service) UploadSubtitle(ctx context.Context, actor model.User, movieID, filename, language string, data []byte) (model.Subtitle, error) {
	bad := map[string]string{}
	filename = strings.TrimSpace(filename)
	if ext := strings.ToLower(path.Ext(filename)); ext != ".srt" && ext != ".vtt" {
		bad["file"] = "Choose an SRT or VTT file."
	} else if strings.ContainsAny(filename, `/\`) || utf8.RuneCountInString(filename) > 200 {
		bad["file"] = "Use a file name under 200 characters, without folders."
	}
	if language = subtitle.Language(language); language == "" {
		bad["language"] = "Choose a language."
	}
	if len(bad) > 0 {
		return model.Subtitle{}, &ValidationError{bad}
	}
	return s.addSubtitle(ctx, actor, model.Subtitle{MovieID: movieID, Language: language, Filename: filename}, data)
}

func (s *Service) addSubtitle(ctx context.Context, actor model.User, sub model.Subtitle, data []byte) (model.Subtitle, error) {
	m, err := s.Movies.Get(ctx, sub.MovieID)
	if err != nil {
		return sub, err
	}
	cues := subtitle.Parse(data)
	if len(cues) == 0 {
		return sub, &ValidationError{map[string]string{"file": "This file has no subtitles that can be read. Try another one."}}
	}
	sub.ID, sub.AddedAt = newID("sub"), s.Now().UTC()
	if err := s.Subtitles.Add(ctx, sub, cues); err != nil {
		return sub, err
	}
	return sub, s.record(ctx, "added", fmt.Sprintf("Added %s subtitles to %s", subtitle.Label(sub.Language), label(m)), actor.Name)
}

// FindSubtitles searches online. The film is recognised by title and year unless
// an IMDb number, or a link holding one, is given.
func (s *Service) FindSubtitles(ctx context.Context, movieID, imdb string) (model.SubtitleSearch, error) {
	out := model.SubtitleSearch{Results: []model.OnlineSubtitle{}}
	if s.OnlineSubtitles == nil {
		return out, ErrNoOnlineSubtitles
	}
	m, err := s.Movies.Get(ctx, movieID)
	if err != nil {
		return out, err
	}
	film := model.FilmMatch{IMDbID: imdbID.FindString(imdb)}
	if strings.TrimSpace(imdb) == "" {
		film, err = s.OnlineSubtitles.Film(ctx, m.Title, m.ReleaseYear)
		if errors.Is(err, repository.ErrNotFound) && m.OriginalTitle != m.Title {
			film, err = s.OnlineSubtitles.Film(ctx, m.OriginalTitle, m.ReleaseYear)
		}
		if errors.Is(err, repository.ErrNotFound) {
			return out, nil
		} else if err != nil {
			return out, err
		}
	} else if film.IMDbID == "" {
		return out, &ValidationError{map[string]string{"imdb": "Paste the film's IMDb link, such as imdb.com/title/tt1196141."}}
	}
	found, err := s.OnlineSubtitles.Search(ctx, film.IMDbID)
	if err != nil {
		return out, err
	}
	out.Film = &film

	// Subtitles made for the same release are the likeliest to be in time with the film.
	f, err := s.Media.ForMovie(ctx, movieID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return out, err
	}
	ours := words(f.Filename)
	shared := func(x model.OnlineSubtitle) (n int) {
		for w := range words(x.Release) {
			if ours[w] {
				n++
			}
		}
		return n
	}
	slices.SortStableFunc(found, func(a, b model.OnlineSubtitle) int { return cmp.Compare(shared(b), shared(a)) })
	count := map[string]int{}
	for _, x := range found {
		if count[x.Language]++; count[x.Language] <= resultsPerLanguage {
			out.Results = append(out.Results, x)
		}
	}
	return out, nil
}

func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		out[w] = true
	}
	return out
}

// FetchSubtitle downloads one of the results of FindSubtitles.
func (s *Service) FetchSubtitle(ctx context.Context, actor model.User, movieID, imdb, id string) (model.Subtitle, error) {
	if s.OnlineSubtitles == nil {
		return model.Subtitle{}, ErrNoOnlineSubtitles
	}
	if imdb != imdbID.FindString(imdb) || imdb == "" || id == "" {
		return model.Subtitle{}, &ValidationError{map[string]string{"id": "Choose a subtitle from the search results."}}
	}
	have, err := s.Subtitles.List(ctx, movieID)
	if err != nil {
		return model.Subtitle{}, err
	}
	if slices.ContainsFunc(have, func(x model.Subtitle) bool { return x.OnlineID == id }) {
		return model.Subtitle{}, repository.ErrConflict
	}
	found, data, err := s.OnlineSubtitles.Download(ctx, imdb, id)
	if err != nil {
		return model.Subtitle{}, err
	}
	return s.addSubtitle(ctx, actor, model.Subtitle{MovieID: movieID, Language: found.Language, Filename: found.Release, OnlineID: id}, data)
}
