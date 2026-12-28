package mock

import (
	"context"
	"slices"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

type storedSubtitle struct {
	model.Subtitle
	cues []model.Cue
}

type subtitles struct{ s *Store }

func (s *Store) Subtitles() repository.Subtitles { return subtitles{s} }

func (r subtitles) List(_ context.Context, movieID string) ([]model.Subtitle, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	out := []model.Subtitle{}
	for _, x := range r.s.subtitles {
		if x.MovieID == movieID {
			out = append(out, x.Subtitle)
		}
	}
	return out, nil
}

func (r subtitles) Cues(_ context.Context, movieID, id string) ([]model.Cue, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	for _, x := range r.s.subtitles {
		if x.MovieID == movieID && x.ID == id {
			return x.cues, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r subtitles) Add(_ context.Context, s model.Subtitle, cues []model.Cue) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.movieIndex(s.MovieID) < 0 {
		return repository.ErrNotFound
	}
	r.s.subtitles = append(r.s.subtitles, storedSubtitle{s, cues})
	return nil
}

func (r subtitles) Remove(_ context.Context, movieID, id string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	i := slices.IndexFunc(r.s.subtitles, func(x storedSubtitle) bool { return x.MovieID == movieID && x.ID == id })
	if i < 0 {
		return repository.ErrNotFound
	}
	r.s.subtitles = slices.Delete(r.s.subtitles, i, i+1)
	return nil
}
