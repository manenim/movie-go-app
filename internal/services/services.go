package services

import (
	"github.com/manenim/movie-app/internal/kafka"
	"github.com/manenim/movie-app/internal/repository"
)

type Services struct {
	Movie MovieService
	Review ReviewService
}

func NewServices(r *repository.Repositories, p *kafka.Producer) *Services {
	return &Services{
		Movie: NewMovieService(r.Movie, p),
		Review: NewReviewService(r.Review),
	}
}