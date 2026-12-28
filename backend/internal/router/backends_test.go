package router_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"cinematheque/internal/model"
	"cinematheque/internal/repository/mock"
	"cinematheque/internal/repository/postgres"
	"cinematheque/internal/service"
)

var testDatabase = os.Getenv("CINEMATHEQUE_TEST_DATABASE_URL")

// freshDatabase creates a schema for one test and drops it afterwards.
func freshDatabase(t *testing.T) *postgres.Store {
	t.Helper()
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, testDatabase)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ToLower(rand.Text()[:12])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	sep := "?"
	if strings.Contains(testDatabase, "?") {
		sep = "&"
	}
	db, err := postgres.Open(ctx, testDatabase+sep+"search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close(ctx)
	})
	return db
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// copyRecords loads the mock records through the repository interfaces.
func copyRecords(t *testing.T, from *mock.Store, to service.Deps) {
	t.Helper()
	ctx := t.Context()
	var errs []error
	for _, m := range must(from.Movies().List(ctx, model.MovieFilter{})).Movies {
		errs = append(errs, to.Movies.Create(ctx, m, must(from.Media().ForMovie(ctx, m.ID))))
	}
	for _, w := range must(from.Watchlist().List(ctx, mock.FirstUserID)) {
		errs = append(errs, to.Watchlist.Add(ctx, w))
	}
	for _, p := range must(from.Progress().List(ctx, mock.FirstUserID)) {
		errs = append(errs, to.Progress.Save(ctx, p))
	}
	for _, a := range must(from.Activity().Recent(ctx, 100)) {
		errs = append(errs, to.Activity.Record(ctx, a))
	}
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

// memoryFiles is a FileStore for tests.
type memoryFiles struct {
	mu  sync.Mutex
	all map[string][]byte
}

func (f *memoryFiles) Put(_ context.Context, key string, r io.Reader, size int64, _ string) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	if int64(len(b)) != size {
		return io.ErrUnexpectedEOF
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.all[key] = b
	return nil
}

type closer struct{ io.ReadSeeker }

func (closer) Close() error { return nil }

func (f *memoryFiles) Open(_ context.Context, key string) (io.ReadSeekCloser, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b, ok := f.all[key]; ok {
		return closer{bytes.NewReader(b)}, nil
	}
	return nil, errors.New("no such file")
}

func (f *memoryFiles) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.all, key)
	return nil
}
