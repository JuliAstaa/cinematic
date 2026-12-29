package service

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
	"cinematheque/internal/transcode"
)

// Converter makes smaller versions of a film while it is being watched.
type Converter interface {
	Probe(ctx context.Context, key string, link func(context.Context) (string, error)) (transcode.Info, error)
	Segment(ctx context.Context, job transcode.Job, n int) (*os.File, error)
	Release(key string)
	Leave(viewer string)
}

// The usual choices. Viewers can also set their own limits, within the bounds below.
var presets = []transcode.Quality{{Height: 2160, Kbps: 20000}, {Height: 1080, Kbps: 8000}, {Height: 720, Kbps: 4000}, {Height: 480, Kbps: 1500}, {Height: 360, Kbps: 800}}

const (
	minHeight, maxHeight = 240, 2160
	minKbps, maxKbps     = 200, 40000
)

// qualities lists the original and every preset that is not larger than the film.
func qualities(height int) []model.Track {
	out := []model.Track{{ID: "original", Label: "Original"}}
	for i, q := range presets {
		// Some films are cropped a few pixels short of a standard size.
		if q.Height <= height*21/20 || i == len(presets)-1 {
			out = append(out, model.Track{ID: fmt.Sprintf("%d-%d", q.Height, q.Kbps), Label: fmt.Sprintf("%dp", q.Height)})
		}
	}
	return out
}

// parseQuality reads "720-4000": the height, then the most kilobits per second.
func parseQuality(s string) (transcode.Quality, bool) {
	height, kbps, ok := strings.Cut(s, "-")
	h, err1 := strconv.Atoi(height)
	k, err2 := strconv.Atoi(kbps)
	ok = ok && err1 == nil && err2 == nil && h >= minHeight && h <= maxHeight && k >= minKbps && k <= maxKbps
	return transcode.Quality{Height: h, Kbps: k}, ok
}

// convertible finds the stored file of a film that can be converted.
func (s *Service) convertible(ctx context.Context, movieID, quality string) (job transcode.Job, info transcode.Info, err error) {
	q, valid := parseQuality(quality)
	if s.Files == nil || s.Converter == nil || !valid {
		return job, info, repository.ErrNotFound
	}
	f, err := s.Media.ForMovie(ctx, movieID)
	if err != nil {
		return job, info, err
	}
	if f.Status != model.MediaReady || !stored(f) {
		return job, info, ErrNotReady
	}
	job = transcode.Job{Key: f.StoragePath, Quality: q, Link: link(s.Files, f.StoragePath)}
	info, err = s.Converter.Probe(ctx, job.Key, job.Link)
	return job, info, err
}

func link(files FileStore, key string) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) { return files.Link(ctx, key) }
}

// Playlist lists the pieces of a converted film.
func (s *Service) Playlist(ctx context.Context, movieID, quality string) (string, error) {
	_, info, err := s.convertible(ctx, movieID, quality)
	if err != nil {
		return "", err
	}
	return transcode.Playlist(info.Duration), nil
}

// Segment returns one piece of a converted film. player tells apart the players that
// one person has open. The caller closes the file.
func (s *Service) Segment(ctx context.Context, user model.User, movieID, player, quality string, n int) (*os.File, error) {
	job, info, err := s.convertible(ctx, movieID, quality)
	if err != nil {
		return nil, err
	}
	if n < 0 || n >= transcode.Segments(info.Duration) || player == "" || len(player) > 40 {
		return nil, repository.ErrNotFound
	}
	job.Viewer = viewer(user, player)
	return s.Converter.Segment(ctx, job, n)
}

// LeaveConversion says that a player no longer needs its converted film.
func (s *Service) LeaveConversion(user model.User, player string) {
	if s.Converter != nil {
		s.Converter.Leave(viewer(user, player))
	}
}

func viewer(user model.User, player string) string { return user.ID + "/" + player }
