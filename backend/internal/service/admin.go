package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

func (s *Service) Dashboard(ctx context.Context) (model.Dashboard, error) {
	var d model.Dashboard
	page, err := s.Movies.List(ctx, model.MovieFilter{Sort: model.SortAdded})
	if err != nil {
		return d, err
	}
	files, err := s.Media.List(ctx)
	if err != nil {
		return d, err
	}
	people, err := s.Users.List(ctx)
	if err != nil {
		return d, err
	}
	if d.Activities, err = s.Activity.Recent(ctx, 8); err != nil {
		return d, err
	}
	d.TotalMovies, d.TotalUsers = page.Total, len(people)
	d.Storage.CapacityBytes = s.StorageCapacity
	d.MediaStatus = map[model.MediaStatus]int{model.MediaReady: 0, model.MediaQueued: 0, model.MediaProcessing: 0, model.MediaFailed: 0}
	for _, f := range files {
		d.Storage.UsedBytes += f.FileSize
		d.MediaStatus[f.Status]++
	}
	for _, m := range page.Movies {
		d.TotalRuntime += m.Runtime
	}
	d.RecentMovies = []model.MovieDetail{}
	for _, m := range page.Movies[:min(5, len(page.Movies))] {
		item, err := s.detail(ctx, m)
		if err != nil {
			return d, err
		}
		d.RecentMovies = append(d.RecentMovies, item)
	}
	return d, nil
}

func (s *Service) AdminMovies(ctx context.Context, f model.MovieFilter) ([]model.MovieDetail, model.MoviePage, error) {
	page, err := s.Movies.List(ctx, f)
	if err != nil {
		return nil, page, err
	}
	out := make([]model.MovieDetail, 0, len(page.Movies))
	for _, m := range page.Movies {
		item, err := s.detail(ctx, m)
		if err != nil {
			return nil, page, err
		}
		out = append(out, item)
	}
	return out, page, nil
}

func (s *Service) MediaFiles(ctx context.Context) ([]model.MediaEntry, error) {
	files, err := s.Media.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.MediaEntry, 0, len(files))
	for _, f := range files {
		m, err := s.Movies.Get(ctx, f.MovieID)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		out = append(out, model.MediaEntry{MediaFile: f, MovieTitle: m.Title})
	}
	return out, nil
}

func (s *Service) SearchMetadata(ctx context.Context, query string) ([]model.MetadataResult, error) {
	if strings.TrimSpace(query) == "" {
		return nil, &ValidationError{map[string]string{"q": "Enter a title to look up."}}
	}
	return s.Metadata.Search(ctx, query)
}

func (s *Service) CreateMovie(ctx context.Context, actor model.User, in model.MovieInput) (model.MovieDetail, error) {
	if err := s.validate(&in); err != nil {
		return model.MovieDetail{}, err
	}
	m := model.Movie{AddedAt: s.Now().UTC()}
	apply(&m, in)
	f := model.MediaFile{ID: newID("media")}
	base := slug(in.Title, in.ReleaseYear)
	for n := 1; ; n++ {
		m.ID = base
		if n > 1 {
			m.ID = fmt.Sprintf("%s-%d", base, n)
		}
		if s.Files == nil {
			queue(&f, m, in.Media)
		} else {
			f = model.MediaFile{ID: f.ID, MovieID: m.ID, Status: model.MediaQueued} // waits for UploadFile
		}
		err := s.Movies.Create(ctx, m, f)
		if errors.Is(err, repository.ErrConflict) {
			continue // same title and year: try the next suffix
		} else if err != nil {
			return model.MovieDetail{}, err
		}
		break
	}
	if err := s.record(ctx, "added", "Added "+label(m), actor.Name); err != nil {
		return model.MovieDetail{}, err
	}
	return s.detail(ctx, m)
}

func (s *Service) UpdateMovie(ctx context.Context, actor model.User, id string, in model.MovieInput) (model.MovieDetail, error) {
	m, err := s.Movies.Get(ctx, id)
	if err != nil {
		return model.MovieDetail{}, err
	}
	if err := s.validate(&in); err != nil {
		return model.MovieDetail{}, err
	}
	apply(&m, in)
	f, err := s.Media.ForMovie(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		f = model.MediaFile{ID: newID("media")}
	} else if err != nil {
		return model.MovieDetail{}, err
	}
	// Only a different file goes back through processing; metadata edits do not.
	// With real storage, files change through UploadFile alone.
	if s.Files == nil {
		if f.Filename != in.Media.Filename || f.Format != in.Media.Format {
			queue(&f, m, in.Media)
		}
		f.FileSize = in.Media.FileSize
	} else if f.MovieID == "" {
		f.MovieID, f.Status = m.ID, model.MediaQueued
	}
	if err := s.Movies.Update(ctx, m, f); err != nil {
		return model.MovieDetail{}, err
	}
	if err := s.record(ctx, "edited", "Edited "+label(m), actor.Name); err != nil {
		return model.MovieDetail{}, err
	}
	return s.detail(ctx, m)
}

func (s *Service) DeleteMovie(ctx context.Context, actor model.User, id string) error {
	m, err := s.Movies.Get(ctx, id)
	if err != nil {
		return err
	}
	f, err := s.Media.ForMovie(ctx, id)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	if err := s.Movies.Delete(ctx, id); err != nil {
		return err
	}
	return errors.Join(s.discard(ctx, f.StoragePath), s.record(ctx, "removed", "Removed "+label(m), actor.Name))
}

func apply(m *model.Movie, in model.MovieInput) {
	m.Title, m.OriginalTitle, m.Overview, m.Director = in.Title, in.OriginalTitle, in.Overview, in.Director
	m.ReleaseYear, m.Runtime, m.Rating, m.Featured = in.ReleaseYear, in.Runtime, in.Rating, in.Featured
	m.Genres, m.Cast, m.PosterURL, m.BackdropURL = in.Genres, in.Cast, in.PosterURL, in.BackdropURL
}

func queue(f *model.MediaFile, m model.Movie, in model.MediaInput) {
	*f = model.MediaFile{ID: f.ID, MovieID: m.ID, Filename: in.Filename, Format: in.Format, FileSize: in.FileSize,
		Status: model.MediaQueued}
	f.StoragePath = fmt.Sprintf("/srv/cinematheque/films/%d/%s", m.ReleaseYear, in.Filename)
}

func slug(title string, year int) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if s := b.String(); s != "" && !strings.HasSuffix(s, "-") && r != '\'' && r != '’' {
			b.WriteByte('-')
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = "film"
	}
	return fmt.Sprintf("%s-%d", s, year)
}

const maxFileSize = 500_000_000_000

// validate trims the input in place and reports every problem at once.
func (s *Service) validate(in *model.MovieInput) error {
	for _, p := range []*string{&in.Title, &in.OriginalTitle, &in.Overview, &in.Director, &in.PosterURL, &in.BackdropURL, &in.Media.Filename} {
		*p = strings.TrimSpace(*p)
	}
	in.Media.Format = strings.ToUpper(strings.TrimSpace(in.Media.Format))
	in.Genres, in.Cast = tidy(in.Genres), tidy(in.Cast)
	if in.OriginalTitle == "" {
		in.OriginalTitle = in.Title
	}

	bad := map[string]string{}
	check := func(ok bool, field, message string) {
		if _, seen := bad[field]; !ok && !seen {
			bad[field] = message
		}
	}
	short := func(v string, n int) bool { return utf8.RuneCountInString(v) <= n }
	latest := s.Now().Year() + 2

	check(in.Title != "", "title", "Enter the film's title.")
	check(short(in.Title, 200), "title", "Keep the title under 200 characters.")
	check(short(in.OriginalTitle, 200), "originalTitle", "Keep the original title under 200 characters.")
	check(in.Overview != "", "overview", "Write a short overview.")
	check(short(in.Overview, 2000), "overview", "Keep the overview under 2,000 characters.")
	check(in.Director != "", "director", "Enter the director's name.")
	check(short(in.Director, 200), "director", "Keep the director's name under 200 characters.")
	check(in.ReleaseYear >= 1888 && in.ReleaseYear <= latest, "releaseYear", fmt.Sprintf("Enter a year between 1888 and %d.", latest))
	check(in.Runtime >= 1 && in.Runtime <= 1440, "runtime", "Enter a runtime between 1 and 1,440 minutes.")
	check(in.Rating >= 0 && in.Rating <= 10, "rating", "Enter a rating between 0 and 10.")
	check(len(in.Genres) > 0, "genres", "Choose at least one genre.")
	check(len(in.Genres) <= 6, "genres", "Choose no more than six genres.")
	check(len(in.Cast) <= 50, "cast", "List no more than 50 cast members.")
	check(validImage(in.PosterURL), "posterUrl", "Enter an http(s) address, or leave this empty.")
	check(validImage(in.BackdropURL), "backdropUrl", "Enter an http(s) address, or leave this empty.")
	if s.Files == nil { // otherwise the uploaded file speaks for itself
		check(in.Media.Format == "MKV" || in.Media.Format == "MP4", "media.format", "Choose MKV or MP4.")
		problem := filenameProblem(in.Media.Filename, in.Media.Format)
		check(problem == "", "media.filename", problem)
		check(in.Media.FileSize > 0 && in.Media.FileSize <= maxFileSize, "media.fileSize", "Enter a file size up to 500 GB.")
	}
	if len(bad) > 0 {
		return &ValidationError{bad}
	}
	return nil
}

func filenameProblem(name, format string) string {
	switch {
	case name == "":
		return "Enter the media file name."
	case strings.ContainsAny(name, `/\`) || utf8.RuneCountInString(name) > 200:
		return "Enter a file name only, without folders."
	case format != "MKV" && format != "MP4":
		return "Choose an MKV or MP4 file."
	case !strings.HasSuffix(strings.ToLower(name), "."+strings.ToLower(format)):
		return "The file extension must match the chosen format."
	}
	return ""
}

func tidy(in []string) []string {
	out := []string{}
	for _, v := range in {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// validImage accepts web addresses and artwork served by this API.
func validImage(v string) bool {
	if v == "" || strings.HasPrefix(v, "/assets/") {
		return true
	}
	u, err := url.Parse(v)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
