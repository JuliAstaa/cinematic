package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

type subtitles struct{ db *pgxpool.Pool }

func (r subtitles) List(ctx context.Context, movieID string) ([]model.Subtitle, error) {
	return collect(ctx, r.db, pgx.RowToStructByPos[model.Subtitle], `SELECT id, movie_id, language, filename, online_id, added_at FROM subtitles WHERE movie_id = $1 ORDER BY added_at, id`, movieID)
}

func (r subtitles) Cues(ctx context.Context, movieID, id string) (cues []model.Cue, err error) {
	text, err := get(ctx, r.db, pgx.RowTo[string], `SELECT cues FROM subtitles WHERE movie_id = $1 AND id = $2`, movieID, id)
	if err != nil {
		return nil, err
	}
	return cues, json.Unmarshal([]byte(text), &cues)
}

func (r subtitles) Add(ctx context.Context, s model.Subtitle, cues []model.Cue) error {
	text, err := json.Marshal(cues)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `INSERT INTO subtitles (id, movie_id, language, filename, online_id, added_at, cues) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		s.ID, s.MovieID, s.Language, s.Filename, s.OnlineID, s.AddedAt, string(text))
	return translate(err)
}

func (r subtitles) Remove(ctx context.Context, movieID, id string) error {
	return one(r.db.Exec(ctx, `DELETE FROM subtitles WHERE movie_id = $1 AND id = $2`, movieID, id))
}

var _ repository.Subtitles = subtitles{}
