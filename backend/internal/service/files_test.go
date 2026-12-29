package service

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// busyFiles never manages to delete, like storage whose file is still being watched.
type busyFiles struct{}

func (busyFiles) Put(context.Context, string, io.Reader, int64, string) error { return nil }
func (busyFiles) Open(context.Context, string) (io.ReadSeekCloser, error)     { return nil, nil }
func (busyFiles) Delete(ctx context.Context, _ string) error {
	<-ctx.Done()
	return ctx.Err()
}

func (busyFiles) Link(context.Context, string) (string, error) { return "", nil }

type activityLog struct {
	repository.Activity
	notes []string
}

func (l *activityLog) Record(ctx context.Context, a model.Activity) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.notes = append(l.notes, a.Message)
	return nil
}

func TestDiscardNotesFilesLeftBehind(t *testing.T) {
	defer func(d time.Duration) { discardTimeout = d }(discardTimeout)
	discardTimeout = 10 * time.Millisecond
	log := &activityLog{}
	s := New(Deps{Files: busyFiles{}, Activity: log, Now: time.Now})
	if err := s.discard(t.Context(), "films/a/b.mp4"); err != nil {
		t.Fatalf("the film is already gone, so this must not fail: %v", err)
	}
	if len(log.notes) != 1 || !strings.Contains(log.notes[0], "films/a/b.mp4") {
		t.Errorf("notes: %q", log.notes)
	}
}
