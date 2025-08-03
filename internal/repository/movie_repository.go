package repository

import (
	"context"

	"github.com/google/uuid"
	db "github.com/manenim/movie-app/internal/db/sqlc"
	"github.com/manenim/movie-app/internal/domain"
)

type movieRepository struct {
	query *db.Queries
}

func NewMovieRepository (q *db.Queries) domain.MovieRepository {
	return &movieRepository{query: q}
}

func (r *movieRepository) Create (ctx context.Context, m domain.Movie) (domain.Movie, error) {
	id := uuid.New()
	arg := db.CreateMovieParams{
		ID: id,
		Title: m.Title,
		Genre: m.Genre,
		ReleaseYear: m.ReleaseYear,
	}

	row, err := r.query.CreateMovie(ctx, arg)

	if err != nil {
		return domain.Movie{}, err
	}

	return mapMovieToRow(&row), nil
}

func (r *movieRepository) GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error) {
	row, err := r.query.GetMovie(ctx, id)

	if err != nil {
		return domain.Movie{}, err
	}

	return mapMovieToRow(&row), nil
}

func (r *movieRepository) ListMovies(ctx context.Context) ([]domain.Movie, error) {
	rows, err := r.query.ListMovies(ctx)

	if err != nil {
		return []domain.Movie{}, err
	}

	movies := make([]domain.Movie, 0, len(rows))
	for _, row := range rows {
		movies = append(movies, mapMovieToRow(&row))
	}

	return movies, nil
}



func mapMovieToRow(row *db.Movie) domain.Movie {
	return domain.Movie{
		ID: row.ID,
		Title: row.Title,
		Genre: row.Genre,
		ReleaseYear: row.ReleaseYear,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}