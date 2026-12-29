// Package service holds the business rules. It depends only on repository
// interfaces, never on a concrete store or on HTTP.
package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// ErrNotReady means the film exists but its media cannot be played yet.
var ErrNotReady = errors.New("media is not ready")

// ValidationError maps input fields to a message a person can act on.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return fmt.Sprintf("%d invalid field(s)", len(e.Fields)) }

type Deps struct {
	Movies          repository.Movies
	Media           repository.Media
	Subtitles       repository.Subtitles
	OnlineSubtitles repository.SubtitleSource // nil turns online search off
	Users           repository.Users
	Watchlist       repository.Watchlist
	Progress        repository.Progress
	Activity        repository.Activity
	Metadata        repository.Metadata
	Streams         StreamResolver
	Files           FileStore // nil simulates files
	Converter       Converter // nil offers films only as they were uploaded
	Now             model.Clock
	StorageCapacity int64
	HashIterations  int // PBKDF2 rounds; zero means the default
}

type Service struct {
	Deps
	sessions *sessions
	throttle *throttle
	hashing  chan struct{} // limits how many password checks run at once
	decoy    string        // checked when a username does not exist
}

func New(d Deps) *Service {
	if d.HashIterations == 0 {
		d.HashIterations = defaultIterations
	}
	decoy, err := hashPassword(newID("decoy"), d.HashIterations)
	if err != nil {
		panic(err) // only possible with invalid constants
	}
	return &Service{Deps: d, decoy: decoy, sessions: newSessions(d.Now), throttle: newThrottle(d.Now), hashing: make(chan struct{}, 4)}
}

func newID(prefix string) string { return prefix + "-" + strings.ToLower(rand.Text()[:12]) }

func (s *Service) record(ctx context.Context, kind, message, actor string) error {
	return s.Activity.Record(ctx, model.Activity{ID: newID("act"), Kind: kind, Message: message, Actor: actor, At: s.Now().UTC()})
}

func label(m model.Movie) string { return fmt.Sprintf("%s (%d)", m.Title, m.ReleaseYear) }

func (s *Service) detail(ctx context.Context, m model.Movie) (model.MovieDetail, error) {
	f, err := s.Media.ForMovie(ctx, m.ID)
	if errors.Is(err, repository.ErrNotFound) {
		return model.MovieDetail{Movie: m}, nil
	}
	return model.MovieDetail{Movie: m, Media: &f}, err
}
