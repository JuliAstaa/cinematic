package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

type movies struct{ db *pgxpool.Pool }

const movieColumns = `id, title, original_title, overview, release_year, runtime, genres, director, cast_members, rating, poster_url, backdrop_url, added_at, featured, play_count`

func scanMovie(row pgx.CollectableRow) (m model.Movie, err error) {
	err = row.Scan(&m.ID, &m.Title, &m.OriginalTitle, &m.Overview, &m.ReleaseYear, &m.Runtime, &m.Genres, &m.Director, &m.Cast, &m.Rating,
		&m.PosterURL, &m.BackdropURL, &m.AddedAt, &m.Featured, &m.PlayCount)
	return m, err
}

func movieArgs(m model.Movie) pgx.NamedArgs {
	return pgx.NamedArgs{"id": m.ID, "title": m.Title, "original": m.OriginalTitle, "overview": m.Overview, "year": m.ReleaseYear, "runtime": m.Runtime,
		"genres": m.Genres, "director": m.Director, "cast": m.Cast, "rating": m.Rating, "poster": m.PosterURL, "backdrop": m.BackdropURL,
		"added": m.AddedAt, "featured": m.Featured, "plays": m.PlayCount}
}

// Titles sort without their article and byte by byte, matching the mock store.
var movieOrder = map[model.MovieSort]string{
	model.SortAdded:   `added_at DESC, id`,
	model.SortTitle:   `regexp_replace(lower(title), '^(the|a|an) ', '') COLLATE "C", id`,
	model.SortYear:    `release_year DESC, added_at DESC, id`,
	model.SortPopular: `play_count DESC, added_at DESC, id`,
}

func (r movies) List(ctx context.Context, f model.MovieFilter) (page model.MoviePage, err error) {
	const where = ` WHERE (@q = '' OR position(lower(@q) IN lower(concat_ws(E'\n', title, original_title, director, array_to_string(cast_members, E'\n')))) > 0)
		AND (@genre = '' OR EXISTS (SELECT FROM unnest(genres) g WHERE lower(g) = lower(@genre)))
		AND (@year = 0 OR release_year = @year)`
	order, ok := movieOrder[f.Sort]
	if !ok {
		order = movieOrder[model.SortAdded]
	}
	args := pgx.NamedArgs{"q": f.Query, "genre": f.Genre, "year": f.Year, "limit": f.Limit, "offset": f.Offset}
	if page.Total, err = get(ctx, r.db, pgx.RowTo[int], `SELECT count(*) FROM movies`+where, args); err != nil {
		return page, err
	}
	if page.Years, err = collect(ctx, r.db, pgx.RowTo[int], `SELECT DISTINCT release_year FROM movies ORDER BY 1 DESC`); err != nil {
		return page, err
	}
	page.Movies, err = collect(ctx, r.db, scanMovie, `SELECT `+movieColumns+` FROM movies`+where+` ORDER BY `+order+` LIMIT NULLIF(@limit::bigint, 0) OFFSET @offset`, args)
	return page, err
}

func (r movies) Get(ctx context.Context, id string) (model.Movie, error) {
	return get(ctx, r.db, scanMovie, `SELECT `+movieColumns+` FROM movies WHERE id = $1`, id)
}

func (r movies) Featured(ctx context.Context) (model.Movie, error) {
	return get(ctx, r.db, scanMovie, `SELECT `+movieColumns+` FROM movies ORDER BY featured DESC, rating DESC, added_at DESC LIMIT 1`)
}

func (r movies) Genres(ctx context.Context) ([]model.Genre, error) {
	return collect(ctx, r.db, pgx.RowToStructByPos[model.Genre], `SELECT g, count(*) FROM movies, unnest(genres) g GROUP BY g ORDER BY g COLLATE "C"`)
}

func unfeatureOthers(ctx context.Context, tx pgx.Tx, m model.Movie) error {
	if !m.Featured {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE movies SET featured = false WHERE featured AND id <> $1`, m.ID)
	return err
}

func (r movies) Create(ctx context.Context, m model.Movie, f model.MediaFile) error {
	return translate(pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := unfeatureOthers(ctx, tx, m); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO movies (`+movieColumns+`) VALUES (@id, @title, @original, @overview, @year, @runtime, @genres, @director, @cast, @rating, @poster, @backdrop, @added, @featured, @plays)`, movieArgs(m)); err != nil {
			return err
		}
		return saveMedia(ctx, tx, f, "")
	}))
}

func (r movies) Update(ctx context.Context, m model.Movie, f model.MediaFile) error {
	return translate(pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := unfeatureOthers(ctx, tx, m); err != nil {
			return err
		}
		// added_at and play_count are not editable, so a stale copy cannot undo a new play.
		tag, err := tx.Exec(ctx, `UPDATE movies SET title = @title, original_title = @original, overview = @overview, release_year = @year, runtime = @runtime,
			genres = @genres, director = @director, cast_members = @cast, rating = @rating, poster_url = @poster, backdrop_url = @backdrop, featured = @featured WHERE id = @id`, movieArgs(m))
		if err := one(tag, err); err != nil {
			return err
		}
		// An upload may have finished since f was read. Only Replace changes stored files.
		return saveMedia(ctx, tx, f, ` WHERE media_files.storage_path NOT LIKE 'films/%'`)
	}))
}

func (r movies) Delete(ctx context.Context, id string) error {
	return one(r.db.Exec(ctx, `DELETE FROM movies WHERE id = $1`, id))
}

func (r movies) IncrementPlays(ctx context.Context, id string) error {
	return one(r.db.Exec(ctx, `UPDATE movies SET play_count = play_count + 1 WHERE id = $1`, id))
}

// ---- Media ----

type media struct{ db *pgxpool.Pool }

const mediaColumns = `id, movie_id, filename, format, resolution, video_codec, audio_codec, file_size, storage_path, status`

func saveMedia(ctx context.Context, tx pgx.Tx, f model.MediaFile, onlyIf string) error {
	_, err := tx.Exec(ctx, `INSERT INTO media_files (`+mediaColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (movie_id) DO UPDATE SET filename = excluded.filename, format = excluded.format, resolution = excluded.resolution, video_codec = excluded.video_codec,
			audio_codec = excluded.audio_codec, file_size = excluded.file_size, storage_path = excluded.storage_path, status = excluded.status`+onlyIf,
		f.ID, f.MovieID, f.Filename, f.Format, f.Resolution, f.VideoCodec, f.AudioCodec, f.FileSize, f.StoragePath, f.Status)
	return err
}

func (r media) List(ctx context.Context) ([]model.MediaFile, error) {
	return collect(ctx, r.db, pgx.RowToStructByPos[model.MediaFile], `SELECT `+mediaColumns+` FROM media_files ORDER BY filename, id`)
}

func (r media) ForMovie(ctx context.Context, movieID string) (model.MediaFile, error) {
	return get(ctx, r.db, pgx.RowToStructByPos[model.MediaFile], `SELECT `+mediaColumns+` FROM media_files WHERE movie_id = $1`, movieID)
}

func (r media) Replace(ctx context.Context, f model.MediaFile) (old model.MediaFile, err error) {
	err = pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		// Locking the film makes simultaneous uploads take turns, so each sees the file it replaces.
		if err := tx.QueryRow(ctx, `SELECT id FROM movies WHERE id = $1 FOR UPDATE`, f.MovieID).Scan(new(string)); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+mediaColumns+` FROM media_files WHERE movie_id = $1`, f.MovieID)
		if err != nil {
			return err
		}
		found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[model.MediaFile])
		if err != nil {
			return err
		}
		if len(found) > 0 {
			old = found[0]
		}
		return saveMedia(ctx, tx, f, "")
	})
	return old, translate(err)
}

var (
	_ repository.Movies = movies{}
	_ repository.Media  = media{}
)
