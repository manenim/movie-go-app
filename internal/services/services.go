package services

import "github.com/manenim/movie-app/internal/repository"

type Services struct {
	Movie MovieService
	Review ReviewService
}

func NewServices(r *repository.Repositories) *Services {
	return &Services{
		Movie: NewMovieService(r.Movie),
		Review: NewReviewService(r.Review),
	}
}