// Package mock is the in-memory repository used until PostgreSQL arrives.
// All sample records live in seed.go and metadata.go.
package mock

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// Store holds every table behind one lock, which keeps cascading writes atomic.
type Store struct {
	mu        sync.RWMutex
	now       model.Clock
	movies    []model.Movie
	media     []model.MediaFile
	subtitles []storedSubtitle
	watchlist []model.WatchlistItem
	progress  []model.WatchProgress
	activity  []model.Activity
	uploaded  map[string]time.Time // media ID -> upload time, for simulated processing
}

func NewStore(now model.Clock) *Store {
	s := &Store{now: now, uploaded: map[string]time.Time{}}
	s.seed(now())
	return s
}

func (s *Store) Movies() repository.Movies       { return movies{s} }
func (s *Store) Media() repository.Media         { return media{s} }
func (s *Store) Watchlist() repository.Watchlist { return watchlist{s} }
func (s *Store) Progress() repository.Progress   { return progress{s} }
func (s *Store) Activity() repository.Activity   { return activity{s} }

// clone protects stored slices from callers that modify a returned movie.
func clone(m model.Movie) model.Movie {
	m.Genres = slices.Clone(m.Genres)
	m.Cast = slices.Clone(m.Cast)
	return m
}

func (s *Store) movieIndex(id string) int {
	return slices.IndexFunc(s.movies, func(m model.Movie) bool { return m.ID == id })
}

// ---- Movies ----

type movies struct{ s *Store }

func (r movies) List(_ context.Context, f model.MovieFilter) (model.MoviePage, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()

	page := model.MoviePage{Movies: []model.Movie{}, Years: []int{}}
	q := strings.ToLower(f.Query)
	for _, m := range r.s.movies {
		page.Years = append(page.Years, m.ReleaseYear)
		if q != "" && !matches(m, q) ||
			f.Genre != "" && !slices.ContainsFunc(m.Genres, func(g string) bool { return strings.EqualFold(g, f.Genre) }) ||
			f.Year != 0 && m.ReleaseYear != f.Year {
			continue
		}
		page.Movies = append(page.Movies, clone(m))
	}
	slices.Sort(page.Years)
	page.Years = slices.Compact(page.Years)
	slices.Reverse(page.Years)

	slices.SortStableFunc(page.Movies, func(a, b model.Movie) int {
		switch f.Sort {
		case model.SortTitle:
			return cmp.Compare(sortTitle(a.Title), sortTitle(b.Title))
		case model.SortYear:
			return cmp.Compare(b.ReleaseYear, a.ReleaseYear)
		case model.SortPopular:
			return cmp.Compare(b.PlayCount, a.PlayCount)
		default:
			return b.AddedAt.Compare(a.AddedAt)
		}
	})

	page.Total = len(page.Movies)
	start := min(f.Offset, page.Total)
	end := page.Total
	if f.Limit > 0 {
		end = min(start+f.Limit, page.Total)
	}
	page.Movies = page.Movies[start:end]
	return page, nil
}

func matches(m model.Movie, q string) bool {
	return strings.Contains(strings.ToLower(strings.Join(append([]string{m.Title, m.OriginalTitle, m.Director}, m.Cast...), "\n")), q)
}

// sortTitle files "The Third Man" under T-h-i-r-d, as a card catalogue would.
func sortTitle(t string) string {
	t = strings.ToLower(t)
	for _, article := range []string{"the ", "a ", "an "} {
		if rest, ok := strings.CutPrefix(t, article); ok {
			return rest
		}
	}
	return t
}

func (r movies) Get(_ context.Context, id string) (model.Movie, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	if i := r.s.movieIndex(id); i >= 0 {
		return clone(r.s.movies[i]), nil
	}
	return model.Movie{}, repository.ErrNotFound
}

// Featured falls back to the best-rated film when nothing carries the flag.
func (r movies) Featured(_ context.Context) (model.Movie, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	if len(r.s.movies) == 0 {
		return model.Movie{}, repository.ErrNotFound
	}
	best := r.s.movies[0]
	for _, m := range r.s.movies {
		if m.Featured {
			return clone(m), nil
		}
		if m.Rating > best.Rating {
			best = m
		}
	}
	return clone(best), nil
}

func (r movies) Genres(_ context.Context) ([]model.Genre, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	counts := map[string]int{}
	for _, m := range r.s.movies {
		for _, g := range m.Genres {
			counts[g]++
		}
	}
	out := make([]model.Genre, 0, len(counts))
	for name, n := range counts {
		out = append(out, model.Genre{Name: name, Count: n})
	}
	slices.SortFunc(out, func(a, b model.Genre) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}

func (s *Store) unfeatureOthers(m model.Movie) {
	if !m.Featured {
		return
	}
	for i := range s.movies {
		if s.movies[i].ID != m.ID {
			s.movies[i].Featured = false
		}
	}
}

func (r movies) Create(_ context.Context, m model.Movie, f model.MediaFile) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.movieIndex(m.ID) >= 0 {
		return repository.ErrConflict
	}
	r.s.unfeatureOthers(m)
	r.s.movies = append(r.s.movies, clone(m))
	r.s.media = append(r.s.media, f)
	r.s.uploaded[f.ID] = r.s.now()
	return nil
}

func (r movies) Update(_ context.Context, m model.Movie, f model.MediaFile) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i := r.s.movieIndex(m.ID)
	if i < 0 {
		return repository.ErrNotFound
	}
	r.s.unfeatureOthers(m)
	r.s.movies[i] = clone(m)
	if j := slices.IndexFunc(r.s.media, func(x model.MediaFile) bool { return x.MovieID == m.ID }); j >= 0 {
		r.s.media[j] = f
	} else {
		r.s.media = append(r.s.media, f)
	}
	if f.Status == model.MediaQueued {
		r.s.uploaded[f.ID] = r.s.now()
	}
	return nil
}

func (r movies) Delete(_ context.Context, id string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i := r.s.movieIndex(id)
	if i < 0 {
		return repository.ErrNotFound
	}
	r.s.movies = slices.Delete(r.s.movies, i, i+1)
	r.s.media = slices.DeleteFunc(r.s.media, func(f model.MediaFile) bool {
		if f.MovieID == id {
			delete(r.s.uploaded, f.ID)
			return true
		}
		return false
	})
	r.s.subtitles = slices.DeleteFunc(r.s.subtitles, func(x storedSubtitle) bool { return x.MovieID == id })
	r.s.watchlist = slices.DeleteFunc(r.s.watchlist, func(w model.WatchlistItem) bool { return w.MovieID == id })
	r.s.progress = slices.DeleteFunc(r.s.progress, func(p model.WatchProgress) bool { return p.MovieID == id })
	return nil
}

func (r movies) IncrementPlays(_ context.Context, id string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i := r.s.movieIndex(id)
	if i < 0 {
		return repository.ErrNotFound
	}
	r.s.movies[i].PlayCount++
	return nil
}

// ---- Media ----

type media struct{ s *Store }

const (
	queueTime   = 6 * time.Second
	processTime = 20 * time.Second
)

// develop simulates the future FFmpeg pipeline: an upload waits, is processed,
// then becomes ready with probed technical details.
func (s *Store) develop(f model.MediaFile) model.MediaFile {
	at, ok := s.uploaded[f.ID]
	if !ok {
		return f
	}
	switch age := s.now().Sub(at); {
	case age < queueTime:
		f.Status = model.MediaQueued
	case age < processTime:
		f.Status = model.MediaProcessing
	default:
		f.Status = model.MediaReady
		f.Resolution, f.VideoCodec, f.AudioCodec = "1920×1080", "H.264", "AAC 2.0"
	}
	return f
}

func (r media) List(_ context.Context) ([]model.MediaFile, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	out := make([]model.MediaFile, len(r.s.media))
	for i, f := range r.s.media {
		out[i] = r.s.develop(f)
	}
	return out, nil
}

func (r media) ForMovie(_ context.Context, movieID string) (model.MediaFile, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	for _, f := range r.s.media {
		if f.MovieID == movieID {
			return r.s.develop(f), nil
		}
	}
	return model.MediaFile{}, repository.ErrNotFound
}

func (r media) Replace(_ context.Context, f model.MediaFile) (old model.MediaFile, err error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.movieIndex(f.MovieID) < 0 {
		return old, repository.ErrNotFound
	}
	for i, x := range r.s.media {
		if x.MovieID == f.MovieID {
			delete(r.s.uploaded, x.ID)
			f.ID = x.ID
			r.s.media[i] = f
			return x, nil
		}
	}
	r.s.media = append(r.s.media, f)
	return old, nil
}

// ---- Watchlist ----

type watchlist struct{ s *Store }

func (r watchlist) List(_ context.Context, userID string) ([]model.WatchlistItem, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	var out []model.WatchlistItem
	for _, w := range r.s.watchlist {
		if w.UserID == userID {
			out = append(out, w)
		}
	}
	slices.SortStableFunc(out, func(a, b model.WatchlistItem) int { return b.AddedAt.Compare(a.AddedAt) })
	return out, nil
}

func (r watchlist) Add(_ context.Context, item model.WatchlistItem) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.movieIndex(item.MovieID) < 0 {
		return repository.ErrNotFound
	}
	for _, w := range r.s.watchlist {
		if w.UserID == item.UserID && w.MovieID == item.MovieID {
			return repository.ErrConflict
		}
	}
	r.s.watchlist = append(r.s.watchlist, item)
	return nil
}

func (r watchlist) Remove(_ context.Context, userID, movieID string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	n := len(r.s.watchlist)
	r.s.watchlist = slices.DeleteFunc(r.s.watchlist, func(w model.WatchlistItem) bool { return w.UserID == userID && w.MovieID == movieID })
	if len(r.s.watchlist) == n {
		return repository.ErrNotFound
	}
	return nil
}

func (r watchlist) Clear(_ context.Context, userID string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.watchlist = slices.DeleteFunc(r.s.watchlist, func(w model.WatchlistItem) bool { return w.UserID == userID })
	return nil
}

// ---- Progress ----

type progress struct{ s *Store }

func (r progress) List(_ context.Context, userID string) ([]model.WatchProgress, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	var out []model.WatchProgress
	for _, p := range r.s.progress {
		if p.UserID == userID {
			out = append(out, p)
		}
	}
	slices.SortStableFunc(out, func(a, b model.WatchProgress) int { return b.LastWatchedAt.Compare(a.LastWatchedAt) })
	return out, nil
}

func (r progress) Get(_ context.Context, userID, movieID string) (model.WatchProgress, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	for _, p := range r.s.progress {
		if p.UserID == userID && p.MovieID == movieID {
			return p, nil
		}
	}
	return model.WatchProgress{}, repository.ErrNotFound
}

func (r progress) Save(_ context.Context, p model.WatchProgress) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.movieIndex(p.MovieID) < 0 {
		return repository.ErrNotFound
	}
	for i, x := range r.s.progress {
		if x.UserID == p.UserID && x.MovieID == p.MovieID {
			p.ID = x.ID
			r.s.progress[i] = p
			return nil
		}
	}
	r.s.progress = append(r.s.progress, p)
	return nil
}

func (r progress) Remove(_ context.Context, userID, movieID string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	n := len(r.s.progress)
	r.s.progress = slices.DeleteFunc(r.s.progress, func(p model.WatchProgress) bool { return p.UserID == userID && p.MovieID == movieID })
	if len(r.s.progress) == n {
		return repository.ErrNotFound
	}
	return nil
}

func (r progress) Clear(_ context.Context, userID string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.progress = slices.DeleteFunc(r.s.progress, func(p model.WatchProgress) bool { return p.UserID == userID })
	return nil
}

// ---- Activity ----

type activity struct{ s *Store }

const activityLimit = 200

func (r activity) Recent(_ context.Context, limit int) ([]model.Activity, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	out := slices.Clone(r.s.activity)
	slices.SortStableFunc(out, func(a, b model.Activity) int { return b.At.Compare(a.At) })
	return out[:min(limit, len(out))], nil
}

func (r activity) Record(_ context.Context, a model.Activity) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	r.s.activity = append(r.s.activity, a)
	if extra := len(r.s.activity) - activityLimit; extra > 0 {
		r.s.activity = slices.Delete(r.s.activity, 0, extra)
	}
	return nil
}
