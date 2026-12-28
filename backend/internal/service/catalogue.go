package service

import (
	"context"

	"cinematheque/internal/model"
)

func (s *Service) ListMovies(ctx context.Context, f model.MovieFilter) (model.MoviePage, error) {
	return s.Movies.List(ctx, f)
}

func (s *Service) Movie(ctx context.Context, id string) (model.MovieDetail, error) {
	m, err := s.Movies.Get(ctx, id)
	if err != nil {
		return model.MovieDetail{}, err
	}
	return s.detail(ctx, m)
}

func (s *Service) Featured(ctx context.Context) (model.MovieDetail, error) {
	m, err := s.Movies.Featured(ctx)
	if err != nil {
		return model.MovieDetail{}, err
	}
	return s.detail(ctx, m)
}

func (s *Service) ListGenres(ctx context.Context) ([]model.Genre, error) { return s.Movies.Genres(ctx) }
