// Package repository defines the persistence contracts used by the services.
// The mock package implements them in memory; a postgres package can follow.
package repository

import (
	"context"
	"errors"

	"cinematheque/internal/model"
)

var (
	ErrNotFound = errors.New("not found")
	// ErrLookupUnavailable means the external film database did not answer properly.
	ErrLookupUnavailable = errors.New("film lookup is unavailable")
	ErrConflict          = errors.New("already exists")
	// ErrSubtitlesUnavailable means the online subtitle service did not answer properly.
	ErrSubtitlesUnavailable = errors.New("online subtitles are unavailable")
)

type Movies interface {
	List(ctx context.Context, f model.MovieFilter) (model.MoviePage, error)
	Get(ctx context.Context, id string) (model.Movie, error)
	Featured(ctx context.Context) (model.Movie, error)
	Genres(ctx context.Context) ([]model.Genre, error)
	// Create and Update store the film and its media file together. When the film
	// is featured, any previously featured film loses the flag.
	Create(ctx context.Context, m model.Movie, f model.MediaFile) error
	Update(ctx context.Context, m model.Movie, f model.MediaFile) error
	// Delete also removes the film's media, watchlist and progress records.
	Delete(ctx context.Context, id string) error
	IncrementPlays(ctx context.Context, id string) error
}

type Media interface {
	List(ctx context.Context) ([]model.MediaFile, error)
	ForMovie(ctx context.Context, movieID string) (model.MediaFile, error)
	// Replace sets a film's file and returns the one it had, if any. It returns
	// ErrNotFound when the film does not exist.
	Replace(ctx context.Context, f model.MediaFile) (old model.MediaFile, err error)
}

type Subtitles interface {
	// List returns a film's subtitles, oldest first, without their text.
	List(ctx context.Context, movieID string) ([]model.Subtitle, error)
	Cues(ctx context.Context, movieID, id string) ([]model.Cue, error)
	// Add returns ErrNotFound when the film does not exist.
	Add(ctx context.Context, s model.Subtitle, cues []model.Cue) error
	Remove(ctx context.Context, movieID, id string) error
}

type Users interface {
	List(ctx context.Context) ([]model.Account, error)
	Get(ctx context.Context, id string) (model.Account, error)
	ByUsername(ctx context.Context, username string) (model.Account, error)
	// Create returns ErrConflict when the username is taken.
	Create(ctx context.Context, a model.Account) error
	SetPassword(ctx context.Context, id, hash string) error
	Delete(ctx context.Context, id string) error
}

type Watchlist interface {
	List(ctx context.Context, userID string) ([]model.WatchlistItem, error)
	// Add returns ErrConflict when the film is already on the list.
	Add(ctx context.Context, item model.WatchlistItem) error
	Remove(ctx context.Context, userID, movieID string) error
	// Clear removes everything belonging to a user.
	Clear(ctx context.Context, userID string) error
}

type Progress interface {
	List(ctx context.Context, userID string) ([]model.WatchProgress, error)
	Get(ctx context.Context, userID, movieID string) (model.WatchProgress, error)
	Save(ctx context.Context, p model.WatchProgress) error
	Remove(ctx context.Context, userID, movieID string) error
	// Clear removes everything belonging to a user.
	Clear(ctx context.Context, userID string) error
}

type Activity interface {
	Recent(ctx context.Context, limit int) ([]model.Activity, error)
	Record(ctx context.Context, a model.Activity) error
}

// Metadata looks films up in an external database such as Wikipedia.
type Metadata interface {
	Search(ctx context.Context, query string) ([]model.MetadataResult, error)
}

// SubtitleSource finds subtitles online by IMDb number.
type SubtitleSource interface {
	// Film returns ErrNotFound when no film fits the title and year.
	Film(ctx context.Context, title string, year int) (model.FilmMatch, error)
	Search(ctx context.Context, imdbID string) ([]model.OnlineSubtitle, error)
	Download(ctx context.Context, imdbID, id string) (model.OnlineSubtitle, []byte, error)
}
