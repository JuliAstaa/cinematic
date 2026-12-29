package service

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// ErrNoStorage means the server runs without object storage, so files are simulated.
var ErrNoStorage = errors.New("file storage is not configured")

// FileStore holds film files under opaque keys.
type FileStore interface {
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Open(ctx context.Context, key string) (io.ReadSeekCloser, error)
	Delete(ctx context.Context, key string) error
	// Link returns a temporary address from which other programs can read a file.
	Link(ctx context.Context, key string) (string, error)
}

var contentTypes = map[string]string{"MP4": "video/mp4", "MKV": "video/x-matroska"}

// formatOf recognises a container from its first bytes, whatever the file is called.
func formatOf(head []byte) string {
	switch {
	case len(head) >= 8 && bytes.Equal(head[4:8], []byte("ftyp")):
		return "MP4"
	case bytes.HasPrefix(head, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return "MKV"
	}
	return ""
}

// UploadFile stores a film's file and makes it the one that plays. Any earlier file
// stays in use until the new one has arrived in full.
func (s *Service) UploadFile(ctx context.Context, actor model.User, movieID, filename string, body io.Reader, size int64) (model.MovieDetail, error) {
	if s.Files == nil {
		return model.MovieDetail{}, ErrNoStorage
	}
	m, err := s.Movies.Get(ctx, movieID)
	if err != nil {
		return model.MovieDetail{}, err
	}
	filename = strings.TrimSpace(filename)
	format := strings.ToUpper(strings.TrimPrefix(path.Ext(filename), "."))
	if msg := filenameProblem(filename, format); msg != "" {
		return model.MovieDetail{}, &ValidationError{map[string]string{"media.filename": msg}}
	}
	if size <= 0 || size > maxFileSize {
		return model.MovieDetail{}, &ValidationError{map[string]string{"media.fileSize": "Choose a file up to 500 GB that is not empty."}}
	}
	buffered := bufio.NewReader(body)
	head, _ := buffered.Peek(12)
	if formatOf(head) != format {
		return model.MovieDetail{}, &ValidationError{map[string]string{"media.filename": "This does not look like a real " + format + " file."}}
	}

	key := fmt.Sprintf("films/%s/%s.%s", m.ID, newID("file"), strings.ToLower(format))
	if err := s.Files.Put(ctx, key, buffered, size, contentTypes[format]); err != nil {
		return model.MovieDetail{}, fmt.Errorf("store %s: %w", key, err)
	}
	old, err := s.Media.Replace(ctx, model.MediaFile{ID: newID("media"), MovieID: m.ID, Filename: filename, Format: format, FileSize: size, StoragePath: key, Status: model.MediaReady})
	if err != nil {
		return model.MovieDetail{}, errors.Join(err, s.discard(ctx, key)) // the film may have been deleted meanwhile
	}
	if err := errors.Join(s.discard(ctx, old.StoragePath), s.record(ctx, "added", "Uploaded "+filename, actor.Name)); err != nil {
		return model.MovieDetail{}, err
	}
	return s.detail(ctx, m)
}

var discardTimeout = 10 * time.Second // shortened by tests

// discard removes a stored file. A failure is written to the activity log rather than
// returned, because the change that made the file unwanted has already succeeded.
func (s *Service) discard(ctx context.Context, key string) error {
	if s.Files == nil || !strings.HasPrefix(key, "films/") {
		return nil
	}
	if s.Converter != nil {
		s.Converter.Release(key)
	}
	// Finish even if the browser has gone, or the file would be left behind.
	ctx = context.WithoutCancel(ctx)
	// Storage makes a deletion wait while someone is still watching the file.
	limited, cancel := context.WithTimeout(ctx, discardTimeout)
	defer cancel()
	if err := s.Files.Delete(limited, key); err != nil {
		return s.record(ctx, "system", "Could not remove "+key+" from storage; delete it by hand", "System")
	}
	return nil
}

// File is an open film, ready to be served with byte ranges.
type File struct {
	io.ReadSeekCloser
	ContentType string
	ETag        string
}

func (s *Service) OpenFile(ctx context.Context, movieID string) (File, error) {
	if s.Files == nil {
		return File{}, repository.ErrNotFound
	}
	f, err := s.Media.ForMovie(ctx, movieID)
	if err != nil {
		return File{}, err
	}
	if f.Status != model.MediaReady || !stored(f) {
		return File{}, ErrNotReady
	}
	body, err := s.Files.Open(ctx, f.StoragePath)
	if err != nil {
		return File{}, fmt.Errorf("open %s: %w", f.StoragePath, err)
	}
	return File{body, contentTypes[f.Format], `"` + path.Base(f.StoragePath) + `"`}, nil
}

func stored(f model.MediaFile) bool { return strings.HasPrefix(f.StoragePath, "films/") }

// StoredFiles plays uploaded films straight from storage (Direct Play), and offers
// smaller versions when there is a converter.
type StoredFiles struct {
	Files     FileStore
	Converter Converter
}

func (x StoredFiles) Resolve(ctx context.Context, m model.Movie, f model.MediaFile) (Stream, error) {
	if !stored(f) {
		return Stream{}, ErrNotReady
	}
	only := []model.Track{{ID: "original", Label: "Original"}}
	base := "/api/v1/movies/" + m.ID
	out := Stream{Source: model.StreamSource{Type: "direct", URL: base + "/stream"}, Subtitles: []model.Track{}, AudioTracks: only, Qualities: only}
	if x.Converter == nil {
		return out, nil
	}
	// A file that cannot be examined cannot be converted either, but may still play as it is.
	if info, err := x.Converter.Probe(ctx, f.StoragePath, link(x.Files, f.StoragePath)); err == nil {
		out.Duration, out.Source.ConvertedURL, out.Qualities = info.Duration, base+"/converted", qualities(info.Height)
	}
	return out, nil
}
