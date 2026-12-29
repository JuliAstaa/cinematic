package service

import (
	"context"
	"errors"
	"math"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// ---- Watchlist ----

func (s *Service) MyList(ctx context.Context, user model.User) ([]model.WatchlistEntry, error) {
	items, err := s.Watchlist.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	out := make([]model.WatchlistEntry, 0, len(items))
	for _, item := range items {
		m, err := s.Movies.Get(ctx, item.MovieID)
		if errors.Is(err, repository.ErrNotFound) {
			continue // deleted between the two reads
		} else if err != nil {
			return nil, err
		}
		out = append(out, model.WatchlistEntry{WatchlistItem: item, Movie: m})
	}
	return out, nil
}

func (s *Service) AddToList(ctx context.Context, user model.User, movieID string) (model.WatchlistItem, error) {
	if movieID == "" {
		return model.WatchlistItem{}, &ValidationError{map[string]string{"movieId": "Choose a film to add."}}
	}
	item := model.WatchlistItem{ID: newID("wl"), UserID: user.ID, MovieID: movieID, AddedAt: s.Now().UTC()}
	return item, s.Watchlist.Add(ctx, item)
}

func (s *Service) RemoveFromList(ctx context.Context, user model.User, movieID string) error {
	return s.Watchlist.Remove(ctx, user.ID, movieID)
}

// ---- Progress ----

func (s *Service) History(ctx context.Context, user model.User) ([]model.ProgressEntry, error) {
	items, err := s.Progress.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	out := make([]model.ProgressEntry, 0, len(items))
	for _, p := range items {
		m, err := s.Movies.Get(ctx, p.MovieID)
		if errors.Is(err, repository.ErrNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		out = append(out, model.ProgressEntry{WatchProgress: p, Completed: p.Completed(), Movie: m})
	}
	return out, nil
}

// SaveProgress records a position. A first viewing, or a restart after
// finishing, also counts as a play.
func (s *Service) SaveProgress(ctx context.Context, user model.User, movieID string, position, duration float64) (model.WatchProgress, error) {
	fields := map[string]string{}
	if !(duration > 0) || math.IsInf(duration, 0) {
		fields["duration"] = "Duration must be greater than zero."
	}
	if !(position >= 0 && position <= duration) {
		fields["currentPosition"] = "Position must be between zero and the duration."
	}
	if len(fields) > 0 {
		return model.WatchProgress{}, &ValidationError{fields}
	}

	m, err := s.Movies.Get(ctx, movieID)
	if err != nil {
		return model.WatchProgress{}, err
	}
	previous, err := s.Progress.Get(ctx, user.ID, movieID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return model.WatchProgress{}, err
	}
	p := model.WatchProgress{ID: newID("wp"), UserID: user.ID, MovieID: movieID, CurrentPosition: position, Duration: duration, LastWatchedAt: s.Now().UTC()}
	if previous.ID != "" {
		p.ID = previous.ID
	}
	if err := s.Progress.Save(ctx, p); err != nil {
		return p, err
	}
	if previous.ID == "" || previous.Completed() && !p.Completed() {
		if err := s.Movies.IncrementPlays(ctx, movieID); err != nil {
			return p, err
		}
		return p, s.record(ctx, "watched", "Started watching "+m.Title, user.Name)
	}
	return p, nil
}

func (s *Service) ClearProgress(ctx context.Context, user model.User, movieID string) error {
	return s.Progress.Remove(ctx, user.ID, movieID)
}

// ---- Playback ----

// Stream is a resolved source together with the tracks it offers.
type Stream struct {
	Source                            model.StreamSource
	Subtitles, AudioTracks, Qualities []model.Track
	Duration                          float64 // seconds; zero when only the catalogue knows
}

// StreamResolver decides how a media file reaches the player.
type StreamResolver interface {
	Resolve(ctx context.Context, m model.Movie, f model.MediaFile) (Stream, error)
}

// DemoReel answers every request with the embedded sample video.
type DemoReel struct{}

func (DemoReel) Resolve(_ context.Context, _ model.Movie, f model.MediaFile) (Stream, error) {
	qualities := []model.Track{{ID: "auto", Label: "Auto"}, {ID: "original", Label: "Original · " + f.Resolution}}
	if f.Resolution == "3840×2160" {
		qualities = append(qualities, model.Track{ID: "1080p", Label: "1080p"})
	}
	return Stream{
		Source:      model.StreamSource{Type: "demo", URL: "/assets/reel/demo-reel.mp4"},
		Subtitles:   []model.Track{{ID: "en", Label: "English"}, {ID: "id", Label: "Bahasa Indonesia"}, {ID: "fr", Label: "Français"}},
		AudioTracks: []model.Track{{ID: "original", Label: "Original · " + f.AudioCodec}, {ID: "stereo", Label: "Stereo mix · AAC 2.0"}, {ID: "commentary", Label: "Commentary · AAC 2.0"}},
		Qualities:   append(qualities, model.Track{ID: "720p", Label: "720p"}, model.Track{ID: "480p", Label: "480p"}),
	}, nil
}

func (s *Service) Playback(ctx context.Context, user model.User, movieID string) (model.Playback, error) {
	m, err := s.Movies.Get(ctx, movieID)
	if err != nil {
		return model.Playback{}, err
	}
	f, err := s.Media.ForMovie(ctx, movieID)
	if errors.Is(err, repository.ErrNotFound) || err == nil && f.Status != model.MediaReady {
		return model.Playback{}, ErrNotReady
	} else if err != nil {
		return model.Playback{}, err
	}
	stream, err := s.Streams.Resolve(ctx, m, f)
	if err != nil {
		return model.Playback{}, err
	}
	stored, err := s.MovieSubtitles(ctx, movieID)
	if err != nil {
		return model.Playback{}, err
	}
	for _, x := range stored {
		stream.Subtitles = append(stream.Subtitles, model.Track{ID: x.ID, Label: x.Label, Language: x.Language})
	}
	out := model.Playback{Movie: m, Source: stream.Source, Duration: float64(m.Runtime * 60),
		Subtitles: stream.Subtitles, AudioTracks: stream.AudioTracks, Qualities: stream.Qualities}
	if stream.Duration > 0 {
		out.Duration = stream.Duration
	}
	p, err := s.Progress.Get(ctx, user.ID, movieID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return out, err
	}
	if !p.Completed() {
		out.ResumePosition = min(p.CurrentPosition, out.Duration)
	}
	return out, nil
}
