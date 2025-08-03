package repository

import (
	db "github.com/manenim/movie-app/internal/db/sqlc"
	"github.com/manenim/movie-app/internal/domain"
)

type Repositories struct {
	Movie domain.MovieRepository
	Review domain.ReviewRepository
}

func NewRepositories(db *db.Queries) *Repositories {
	return &Repositories{
		Movie: NewMovieRepository(db),
		Review: NewReviewRepository(db),
	}
}