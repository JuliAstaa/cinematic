package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cinematheque/internal/model"
)

// ---- Users ----

type users struct{ db *pgxpool.Pool }

const userColumns = `id, username, name, email, role, avatar, created_at, password_hash`

func scanAccount(row pgx.CollectableRow) (a model.Account, err error) {
	err = row.Scan(&a.ID, &a.Username, &a.Name, &a.Email, &a.Role, &a.Avatar, &a.CreatedAt, &a.PasswordHash)
	return a, err
}

func (r users) List(ctx context.Context) ([]model.Account, error) {
	return collect(ctx, r.db, scanAccount, `SELECT `+userColumns+` FROM users ORDER BY created_at, id`)
}

func (r users) Get(ctx context.Context, id string) (model.Account, error) {
	return get(ctx, r.db, scanAccount, `SELECT `+userColumns+` FROM users WHERE id = $1`, id)
}

func (r users) ByUsername(ctx context.Context, username string) (model.Account, error) {
	return get(ctx, r.db, scanAccount, `SELECT `+userColumns+` FROM users WHERE username = $1`, username)
}

func (r users) Create(ctx context.Context, a model.Account) error {
	return one(r.db.Exec(ctx, `INSERT INTO users (`+userColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		a.ID, a.Username, a.Name, a.Email, a.Role, a.Avatar, a.CreatedAt, a.PasswordHash))
}

func (r users) SetPassword(ctx context.Context, id, hash string) error {
	return one(r.db.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, id, hash))
}

func (r users) Delete(ctx context.Context, id string) error {
	return one(r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id))
}

// ---- Watchlist ----

type watchlist struct{ db *pgxpool.Pool }

func (r watchlist) List(ctx context.Context, userID string) ([]model.WatchlistItem, error) {
	return collect(ctx, r.db, pgx.RowToStructByPos[model.WatchlistItem], `SELECT id, user_id, movie_id, added_at FROM watchlist WHERE user_id = $1 ORDER BY added_at DESC, id`, userID)
}

func (r watchlist) Add(ctx context.Context, w model.WatchlistItem) error {
	return one(r.db.Exec(ctx, `INSERT INTO watchlist (id, user_id, movie_id, added_at) VALUES ($1, $2, $3, $4)`, w.ID, w.UserID, w.MovieID, w.AddedAt))
}

func (r watchlist) Remove(ctx context.Context, userID, movieID string) error {
	return one(r.db.Exec(ctx, `DELETE FROM watchlist WHERE user_id = $1 AND movie_id = $2`, userID, movieID))
}

func (r watchlist) Clear(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM watchlist WHERE user_id = $1`, userID)
	return err
}

// ---- Progress ----

type progress struct{ db *pgxpool.Pool }

const progressColumns = `id, user_id, movie_id, current_position, duration, last_watched_at`

func (r progress) List(ctx context.Context, userID string) ([]model.WatchProgress, error) {
	return collect(ctx, r.db, pgx.RowToStructByPos[model.WatchProgress], `SELECT `+progressColumns+` FROM watch_progress WHERE user_id = $1 ORDER BY last_watched_at DESC, id`, userID)
}

func (r progress) Get(ctx context.Context, userID, movieID string) (model.WatchProgress, error) {
	return get(ctx, r.db, pgx.RowToStructByPos[model.WatchProgress], `SELECT `+progressColumns+` FROM watch_progress WHERE user_id = $1 AND movie_id = $2`, userID, movieID)
}

func (r progress) Save(ctx context.Context, p model.WatchProgress) error {
	return one(r.db.Exec(ctx, `INSERT INTO watch_progress (`+progressColumns+`) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, movie_id) DO UPDATE SET current_position = excluded.current_position, duration = excluded.duration, last_watched_at = excluded.last_watched_at`,
		p.ID, p.UserID, p.MovieID, p.CurrentPosition, p.Duration, p.LastWatchedAt))
}

func (r progress) Remove(ctx context.Context, userID, movieID string) error {
	return one(r.db.Exec(ctx, `DELETE FROM watch_progress WHERE user_id = $1 AND movie_id = $2`, userID, movieID))
}

func (r progress) Clear(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM watch_progress WHERE user_id = $1`, userID)
	return err
}

// ---- Activity ----

type activity struct{ db *pgxpool.Pool }

func (r activity) Recent(ctx context.Context, limit int) ([]model.Activity, error) {
	return collect(ctx, r.db, pgx.RowToStructByPos[model.Activity], `SELECT id, kind, message, actor, at FROM activity ORDER BY at DESC, id LIMIT $1`, limit)
}

func (r activity) Record(ctx context.Context, a model.Activity) error {
	return one(r.db.Exec(ctx, `INSERT INTO activity (id, kind, message, actor, at) VALUES ($1, $2, $3, $4, $5)`, a.ID, a.Kind, a.Message, a.Actor, a.At))
}
