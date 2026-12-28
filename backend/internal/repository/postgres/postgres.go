// Package postgres implements the repository interfaces on PostgreSQL.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"cinematheque/internal/config"
	"cinematheque/internal/repository"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct{ db *pgxpool.Pool }

// URL builds a connection address, escaping whatever the password contains.
func URL(c config.Database) string {
	u := url.URL{Scheme: "postgres", User: url.UserPassword(c.User, c.Password), Host: c.Host + ":" + c.Port, Path: "/" + c.Name,
		RawQuery: url.Values{"sslmode": {c.SSLMode}, "connect_timeout": {"5"}}.Encode()}
	return u.String()
}

// Open connects and brings the schema up to date.
func Open(ctx context.Context, address string) (*Store, error) {
	db, err := pgxpool.New(ctx, address)
	if err != nil {
		return nil, err
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func (s *Store) Close() { s.db.Close() }

func (s *Store) Movies() repository.Movies       { return movies{s.db} }
func (s *Store) Media() repository.Media         { return media{s.db} }
func (s *Store) Subtitles() repository.Subtitles { return subtitles{s.db} }
func (s *Store) Users() repository.Users         { return users{s.db} }
func (s *Store) Watchlist() repository.Watchlist { return watchlist{s.db} }
func (s *Store) Progress() repository.Progress   { return progress{s.db} }
func (s *Store) Activity() repository.Activity   { return activity{s.db} }

// migrate applies each new file in migrations once, in name order. The lock stops
// two servers starting together from both trying.
func migrate(ctx context.Context, db *pgxpool.Pool) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7236481)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		for _, name := range files {
			tag, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1) ON CONFLICT DO NOTHING`, name)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue
			}
			sql, err := migrations.ReadFile(name)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}

// translate maps PostgreSQL errors onto the repository's own.
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pg.Code {
		case "23505": // unique_violation
			return repository.ErrConflict
		case "23503": // foreign_key_violation: the film or user is gone
			return repository.ErrNotFound
		}
	}
	return err
}

// one reports ErrNotFound when a statement touched nothing.
func one(tag pgconn.CommandTag, err error) error {
	if err == nil && tag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return translate(err)
}

func collect[T any](ctx context.Context, db *pgxpool.Pool, scan pgx.RowToFunc[T], sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]T{}, rows, scan)
}

func get[T any](ctx context.Context, db *pgxpool.Pool, scan pgx.RowToFunc[T], sql string, args ...any) (T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		var zero T
		return zero, err
	}
	v, err := pgx.CollectExactlyOneRow(rows, scan)
	return v, translate(err)
}
