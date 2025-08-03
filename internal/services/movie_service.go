package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/manenim/movie-app/internal/domain"
)

type MovieService interface {
	Create(ctx context.Context, m domain.Movie) (domain.Movie, error) 
	GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error)
	ListMovies(ctx context.Context) ([]domain.Movie, error)
}

type movieService struct {
	repo domain.MovieRepository
}

func NewMovieService(r domain.MovieRepository) MovieService {
	return &movieService{repo: r}
}


func (s *movieService) Create(ctx context.Context, m domain.Movie) (domain.Movie, error) {
	return s.repo.Create(ctx, m)
}

func (s *movieService) GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error) {
	return s.repo.GetMovie(ctx, id)
}

func (s *movieService) ListMovies(ctx context.Context) ([]domain.Movie, error) {
	return s.repo.ListMovies(ctx)
}

