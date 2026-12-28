package mock

import (
	"context"
	"time"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// CopySamples adds the sample films to another, empty repository. Their files do not
// exist, so they wait for an upload.
func CopySamples(ctx context.Context, into repository.Movies) (int, error) {
	page, err := into.List(ctx, model.MovieFilter{Limit: 1})
	if err != nil || page.Total > 0 {
		return 0, err
	}
	s := NewStore(time.Now)
	for i, m := range s.movies {
		m.PlayCount = 0
		f := model.MediaFile{ID: s.media[i].ID, MovieID: m.ID, Status: model.MediaQueued}
		if err := into.Create(ctx, m, f); err != nil {
			return i, err
		}
	}
	return len(s.movies), nil
}
